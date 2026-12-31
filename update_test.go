package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUpdate(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	key := base64.StdEncoding.EncodeToString(pub)
	exe := []byte("a new Solarium")
	sum := sha256.Sum256(exe)
	list, _ := json.Marshal(map[string]any{"app": "solarium", "version": "99.0.0", "files": map[string]string{updateAsset: hex.EncodeToString(sum[:])}})
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, list))
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch filepath.Base(r.URL.Path) {
		case "latest":
			fmt.Fprintf(w, `{"tag_name":"v99.0.0","html_url":"x","assets":[{"name":%q,"browser_download_url":"%s/exe"},{"name":%q,"browser_download_url":"%s/list"},{"name":%q,"browser_download_url":"%s/sig"}]}`,
				updateAsset, s.URL, updateList, s.URL, updateList+".sig", s.URL)
		case "exe":
			w.Write(exe)
		case "list":
			w.Write(list)
		case "sig":
			fmt.Fprint(w, sig)
		}
	}))
	defer s.Close()
	a := newApp(t.TempDir(), "")
	if err := a.lookForUpdate(s.URL); err != nil || a.update == nil || !a.update.Easy {
		t.Fatal(err, a.update)
	}
	own, _ := ownPath()
	defer os.Remove(own + ".new")
	if err := a.getUpdate(a.update, updateKey); err == nil {
		t.Error("took an update signed with another key")
	}
	if err := a.getUpdate(a.update, key); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(own + ".new"); string(b) != string(exe) {
		t.Error("wrong file")
	}
	os.Remove(own + ".new")
	exe = []byte("something else")
	if err := a.getUpdate(a.update, key); err == nil {
		t.Error("took a changed program")
	}
	if _, err := os.Stat(own + ".new"); err == nil {
		t.Error("left the bad file behind")
	}
}

// The old address may one day hold another app called Terra Nova. That's never offered as a Solarium.
func TestOtherApp(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/AuroraDizon/TerraNova/") {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"tag_name":"v99.0.0","html_url":"x","assets":[{"name":"TerraNova.exe","browser_download_url":"x"},{"name":"TerraNova-update.json","browser_download_url":"x"}]}`)
	}))
	defer s.Close()
	a := newApp(t.TempDir(), "")
	if err := a.lookForUpdate(s.URL); err != nil || a.update != nil {
		t.Fatal(err, a.update)
	}
}

func TestSwap(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("needs sh")
	}
	d := t.TempDir()
	exe, ok := filepath.Join(d, "Solarium.exe"), filepath.Join(d, "ok")
	script := func(p, s string) { os.WriteFile(p, []byte("#!"+sh+"\n"+s+"\n"), 0o755) }
	script(exe, "old")
	script(exe+".new", "echo hi > "+ok+"; sleep 1")
	if err := takeOver(exe, ok, nil, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	script(exe, "the good one")
	script(exe+".new", "exit 1")
	if err := takeOver(exe, ok, nil, 5*time.Second); err == nil {
		t.Error("a broken update was kept")
	}
	if b, _ := os.ReadFile(exe); !strings.Contains(string(b), "the good one") {
		t.Error("the old one isn't back")
	}
}
