package main

// What the timer, the charts and the writing boxes ask for, and Solarium's windows.

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Frame is where a window is, in the screen's own dots.
type Frame struct{ X, Y, W, H int }

// firstSize is for a window that wasn't open before.
var firstSize = map[string][2]int{"main": {1180, 800}, "timer": {400, 640}, "charts": {1000, 800}, "ideas": {860, 640}, "hansei": {780, 780}}

// Frames remembers where each window was and which ones stay on top.
type Frames struct {
	mu    sync.Mutex
	dir   string
	Pins  map[string]bool  `json:"pins"`
	Where map[string]Frame `json:"where"`
	news  chan struct{}
}

func openFrames(dir string) *Frames {
	l := load[struct {
		Pins  map[string]bool
		Where map[string]Frame
	}](dir, "windows")
	f := &Frames{dir: dir, Pins: l.Pins, Where: l.Where, news: make(chan struct{}, 1)}
	if f.Pins == nil {
		f.Pins = map[string]bool{"timer": true} // a timer is there to be seen
	}
	if f.Where == nil {
		f.Where = map[string]Frame{}
	}
	return f
}

func (f *Frames) pin(id string) bool    { f.mu.Lock(); defer f.mu.Unlock(); return f.Pins[id] }
func (f *Frames) where(id string) Frame { f.mu.Lock(); defer f.mu.Unlock(); return f.Where[id] }
func (f *Frames) pinned() map[string]bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return maps.Clone(f.Pins)
}

func (f *Frames) setPin(id string, on bool) {
	f.mu.Lock()
	f.Pins[id] = on
	save(f.dir, "windows", f)
	f.mu.Unlock()
	f.look()
}

func (f *Frames) moved(id string, to Frame) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Where[id] != to {
		f.Where[id] = to
		save(f.dir, "windows", f)
	}
}

// look has the windows looked after right away.
func (f *Frames) look() {
	select {
	case f.news <- struct{}{}:
	default:
	}
}

// rang: the sand ran out.
func (a *App) rang(string) {
	if !a.clock.quiet() {
		play(chime())
	}
	if h := findWindow(isPage("timer")); h != 0 {
		flash(h)
		return
	}
	if h := findWindow(isPage("main")); h != 0 {
		flash(h)
		return
	}
	a.mu.Lock()
	open := len(a.windows) > 0
	if !open {
		a.seen = time.Now().Add(30 * time.Second) // wait for the new window
	}
	a.mu.Unlock()
	if !open && a.choices.linger() {
		openWindow(a.ticket("timer"), a.profile)
	}
}

// focusAPI answers what's asked here, or says it's not for it.
func (a *App) focusAPI(w http.ResponseWriter, r *http.Request, what string) bool {
	q := r.URL.Query()
	saved := func(err error) {
		if err != nil {
			fail(w, 500, "Solarium couldn't save that. "+err.Error())
			return
		}
		reply(w, 200, map[string]any{})
	}
	body := func(v any) bool {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(v) != nil {
			fail(w, 400, "Solarium couldn't read that.")
			return false
		}
		return true
	}
	switch what {
	case "timer":
		n, _ := strconv.Atoi(q.Get("n"))
		if !a.clock.do(q.Get("do"), n) {
			fail(w, 404, "That isn't possible.")
			return true
		}
		reply(w, 200, map[string]any{})
	case "length":
		n, _ := strconv.Atoi(q.Get("n"))
		if err := a.clock.length(n); err != nil {
			fail(w, 400, err.Error())
			return true
		}
		reply(w, 200, map[string]any{})
	case "project":
		a.clock.project(q.Get("name"))
		reply(w, 200, map[string]any{})
	case "time":
		a.clock.mu.Lock()
		out := map[string]any{"version": a.clock.log.Version, "entries": append([]Entry{}, a.clock.log.Entries...), "undated": a.clock.log.leftover(), "imported": len(a.clock.log.Totals) > 0}
		a.clock.mu.Unlock()
		reply(w, 200, out)
	case "import":
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<20))
		if err != nil {
			fail(w, 400, "That file is too big.")
			return true
		}
		got, err := a.clock.bringIn(q.Get("name"), b)
		if err != nil {
			fail(w, 400, err.Error())
			return true
		}
		reply(w, 200, got)
	case "forget-toggl":
		saved(a.clock.forgetToggl())
	case "song":
		a.songAPI(w, q)
	case "writing":
		a.writing.mu.Lock()
		b, err := json.Marshal(a.writing)
		a.writing.mu.Unlock()
		if err != nil {
			fail(w, 500, err.Error())
			return true
		}
		reply(w, 200, json.RawMessage(b))
	case "idea":
		var in Idea
		if !body(&in) {
			return true
		}
		if !goodID.MatchString(in.ID) {
			fail(w, 400, "That isn't possible.")
			return true
		}
		saved(a.writing.idea(in))
	case "idea-drop":
		saved(a.writing.drop(q.Get("id")))
	case "hansei":
		var in Hansei
		if !body(&in) {
			return true
		}
		if !isMonday(q.Get("week")) {
			fail(w, 400, "That isn't possible.")
			return true
		}
		saved(a.writing.week(q.Get("week"), in))
	case "pin", "pop":
		id := q.Get("win")
		if pages[id] == "" {
			fail(w, 404, "That isn't possible.")
			return true
		}
		if what == "pin" {
			a.frames.setPin(id, q.Get("on") == "1")
			a.changed()
			reply(w, 200, map[string]any{})
			return true
		}
		h := findWindow(isPage(id))
		if h != 0 {
			raise(h)
		}
		reply(w, 200, map[string]any{"already": h != 0})
	default:
		return false
	}
	return true
}

// bringIn adds a file from Toggl to the time.
func (c *Clock) bringIn(name string, b []byte) (got added, err error) {
	entries, totals, err := readToggl(name, b)
	if err != nil {
		return
	}
	twins(entries)
	c.mu.Lock()
	if entries != nil {
		got = c.log.merge(entries)
	} else {
		got, err = c.log.mergeTotals(totals)
	}
	if err == nil {
		err = saveKept(c.dir, "time", c.log)
	}
	c.mu.Unlock()
	c.tell()
	return
}

// forgetToggl takes everything from Toggl out again and leaves Solarium's own time.
func (c *Clock) forgetToggl() error {
	c.mu.Lock()
	own := []Entry{}
	for _, e := range c.log.Entries {
		if !e.Toggl {
			own = append(own, e)
		}
	}
	c.log.Entries, c.log.Totals = own, nil
	c.log.Version++
	err := saveKept(c.dir, "time", c.log)
	c.mu.Unlock()
	c.tell()
	return err
}
