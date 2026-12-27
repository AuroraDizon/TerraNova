package main

// One-click updates. Each release on GitHub carries TerraNova-update.json (its version and the
// SHA-256 of the program) and TerraNova-update.json.sig, signed with the project's private update key
// (tools/signrelease). Terra Nova only installs what that key signed. A fork puts its own project name
// and public key here.
//
// Installing: the new program is downloaded beside this one and checked, this one is renamed to
// TerraNova.exe.old (Windows allows that while it runs), and the new one takes its name and starts. If
// its window doesn't open, the old one is put back.

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	project      = "AuroraDizon/TerraNova"
	updateKey    = "abMW526DP5f1Vm+t0yqB0T5+djyJaVfmppKRhX9OSsA="
	updateAsset  = "TerraNova.exe"
	updateList   = "TerraNova-update.json"
	updateMaxExe = 200 << 20
	releasesAPI  = "https://api.github.com"
)

type update struct {
	Version string `json:"version"`
	Page    string `json:"page"`
	Easy    bool   `json:"easy"` // can be installed with one click
	Stage   string `json:"stage,omitempty"`
	Percent int    `json:"percent"`
	Err     string `json:"error,omitempty"`
	exe     string
	list    string
	sig     string
}

// newer compares versions like 1.2.10.
func newer(a, b string) bool {
	parts := func(s string) [3]int {
		var out [3]int
		for i, p := range strings.SplitN(strings.TrimPrefix(s, "v"), ".", 3) {
			n, err := strconv.Atoi(p)
			if err != nil {
				return [3]int{-1}
			}
			out[i] = n
		}
		return out
	}
	x, y := parts(a), parts(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

var errNothingThere = errors.New("The update isn't on GitHub any more.")

func fetch(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "TerraNova/"+appVersion)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New("GitHub couldn't be reached.")
	}
	if r.StatusCode == 404 {
		r.Body.Close()
		return nil, errNothingThere
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, fmt.Errorf("GitHub answered %d.", r.StatusCode)
	}
	return r, nil
}

func fetchSmall(url string) ([]byte, error) {
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	r, err := fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	return io.ReadAll(io.LimitReader(r.Body, 1<<20))
}

// watchUpdates looks for a new version whenever Terra Nova is opened, and twice a day while it stays
// open, unless that's switched off.
func (a *App) watchUpdates() {
	time.Sleep(4 * time.Second) // the planets come first
	for {
		if a.choices.looks() {
			a.lookForUpdate(releasesAPI)
		}
		time.Sleep(12 * time.Hour)
	}
}

// Choices are the switches of Terra Nova itself, in settings.json.
type Choices struct {
	mu       sync.Mutex
	dir      string
	NoChecks bool `json:"noChecks"` // don't look for new versions
	Timer    bool `json:"timer"`    // the focus timer is behind the Earth; off until someone wants it
}

func openChoices(dir string) *Choices {
	c := &Choices{dir: dir}
	l := load[struct{ NoChecks, Timer bool }](dir, "settings")
	c.NoChecks, c.Timer = l.NoChecks, l.Timer
	return c
}

func (c *Choices) looks() bool { c.mu.Lock(); defer c.mu.Unlock(); return !c.NoChecks }
func (c *Choices) setLooks(on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.NoChecks = !on
	return save(c.dir, "settings", c)
}

func (c *Choices) timer() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.Timer }
func (c *Choices) setTimer(on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Timer = on
	return save(c.dir, "settings", c)
}

// useTimer turns the focus timer on or off. Off, nothing of it goes on unseen: the sand stands still,
// the sounds stop, and what was worked is kept.
func (a *App) useTimer(on bool) error {
	if err := a.choices.setTimer(on); err != nil {
		return err
	}
	if !on {
		a.clock.do("pause", 0)
		a.song.mu.Lock()
		a.song.playing = false
		a.song.mu.Unlock()
	}
	a.changed()
	return nil
}

func (a *App) updateAPI(w http.ResponseWriter, r *http.Request, what string) bool {
	var err error
	out := map[string]any{}
	switch what {
	case "update":
		if a.clock.running() {
			err = errors.New("The timer is running. Update when it's done, or pause it.")
			break
		}
		err = a.startUpdate()
	case "update-look":
		if err = a.lookForUpdate(releasesAPI); err == nil {
			a.mu.Lock()
			out["found"] = a.update != nil
			a.mu.Unlock()
		}
	case "update-checks":
		err = a.choices.setLooks(r.URL.Query().Get("on") == "1")
		a.changed()
	case "use-timer":
		err = a.useTimer(r.URL.Query().Get("on") == "1")
	case "update-page":
		a.mu.Lock()
		u := a.update
		a.mu.Unlock()
		if u == nil || !strings.HasPrefix(u.Page, "https://github.com/"+project+"/") {
			err = errNothingThere
			break
		}
		err = launch(u.Page)
	default:
		return false
	}
	if err != nil {
		fail(w, 400, err.Error())
		return true
	}
	reply(w, 200, out)
	return true
}

func (a *App) lookForUpdate(api string) error {
	b, err := fetchSmall(api + "/repos/" + project + "/releases/latest")
	if err == errNothingThere {
		return nil // nothing released yet
	}
	if err != nil {
		return err
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Page   string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if json.Unmarshal(b, &rel) != nil || !newer(rel.Tag, appVersion) {
		return nil
	}
	u := &update{Version: strings.TrimPrefix(rel.Tag, "v"), Page: rel.Page}
	for _, x := range rel.Assets {
		if !strings.HasPrefix(x.URL, "https://github.com/"+project+"/releases/download/") && api == releasesAPI {
			continue
		}
		switch x.Name {
		case updateAsset:
			u.exe = x.URL
		case updateList:
			u.list = x.URL
		case updateList + ".sig":
			u.sig = x.URL
		}
	}
	u.Easy = u.exe != "" && u.list != "" && u.sig != ""
	a.mu.Lock()
	if a.update == nil || a.update.Stage == "" || a.update.Stage == "error" {
		a.update = u
	}
	a.mu.Unlock()
	a.changed()
	return nil
}

// checkList reads the release's signed list and gives the program's SHA-256.
func checkList(list, sig []byte, key, version string) (string, error) {
	pub, err := base64.StdEncoding.DecodeString(key)
	s, err2 := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, list, s) {
		return "", errors.New("The update's signature doesn't match, so it wasn't installed.")
	}
	var m struct {
		App, Version string
		Files        map[string]string
	}
	if json.Unmarshal(list, &m) != nil || m.App != "terranova" || m.Version != version || !newer(m.Version, appVersion) || m.Files[updateAsset] == "" {
		return "", errors.New("The update's list doesn't match this release, so it wasn't installed.")
	}
	return m.Files[updateAsset], nil
}

func ownPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if e, err := filepath.EvalSymlinks(exe); err == nil {
		exe = e
	}
	return exe, nil
}

func (a *App) startUpdate() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	u := a.update
	if u == nil || !u.Easy {
		return errors.New("There's no update to install.")
	}
	if u.Stage == "getting" || u.Stage == "swapping" {
		return nil
	}
	u.Stage, u.Err, u.Percent = "getting", "", 0
	go func() {
		err := a.getUpdate(u, updateKey)
		if err != nil {
			a.mu.Lock()
			u.Stage, u.Err = "error", err.Error()
			a.mu.Unlock()
			a.changed()
			return
		}
		a.swap <- u.Version
	}()
	go a.changed()
	return nil
}

// getUpdate downloads the new program beside this one, and checks it.
func (a *App) getUpdate(u *update, key string) error {
	list, err := fetchSmall(u.list)
	if err != nil {
		return err
	}
	sig, err := fetchSmall(u.sig)
	if err != nil {
		return err
	}
	want, err := checkList(list, sig, key, u.Version)
	if err != nil {
		return err
	}
	exe, err := ownPath()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(exe+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return errors.New("Terra Nova can't change the folder it's in (" + filepath.Dir(exe) + "). Move Terra Nova to a folder of your own, or get the update from its page.")
	}
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Minute)
	defer stop()
	r, err := fetch(ctx, u.exe)
	if err == nil {
		h, got, last := sha256.New(), int64(0), -1
		_, err = io.Copy(io.MultiWriter(f, h), &counted{io.LimitReader(r.Body, updateMaxExe), func(n int64) {
			got += n
			if p := int(got * 100 / max(r.ContentLength, 1)); r.ContentLength > 0 && p != last {
				last = p
				a.mu.Lock()
				u.Percent = p
				a.mu.Unlock()
				a.changed()
			}
		}})
		r.Body.Close()
		if err != nil {
			err = errors.New("The download stopped part way. Try again.")
		} else if hex.EncodeToString(h.Sum(nil)) != want {
			err = errors.New("The downloaded file isn't the one that was signed, so it wasn't installed.")
		}
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(exe + ".new")
	}
	return err
}

// takeOver puts the new program in place and starts it. It runs when the windows are closed and the
// port is free. ok is the file the new one writes once its window is open.
func takeOver(exe, ok string, args []string, wait time.Duration) error {
	old := exe + ".old"
	os.Remove(ok)
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(exe+".new", exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	c := exec.Command(exe, args...)
	err := c.Start()
	if err == nil {
		gone := make(chan bool)
		go func() { c.Wait(); close(gone) }()
		end := time.After(wait)
		for err == nil {
			select {
			case <-gone:
				err = errors.New("it closed again")
			case <-end:
				c.Process.Kill()
				<-gone
				err = errors.New("its window didn't open")
			case <-time.After(300 * time.Millisecond):
				if _, e := os.Stat(ok); e == nil {
					return nil
				}
			}
		}
	}
	os.Remove(exe + ".failed")
	os.Rename(exe, exe+".failed")
	os.Rename(old, exe)
	return err
}

// counted tells how much has been read so far.
type counted struct {
	io.Reader
	tell func(n int64)
}

func (c *counted) Read(b []byte) (int, error) {
	n, err := c.Reader.Read(b)
	c.tell(int64(n))
	return n, err
}
