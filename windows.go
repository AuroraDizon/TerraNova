package main

// Where Solarium's window was, and whether it stays on top of others.

import (
	"maps"
	"net/http"
	"sync"
)

// Frame is where a window is, in the screen's own dots.
type Frame struct{ X, Y, W, H int }

// firstSize is for a window that wasn't open before.
var firstSize = map[string][2]int{"main": {1180, 800}}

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
		f.Pins = map[string]bool{}
	}
	if f.Where == nil {
		f.Where = map[string]Frame{}
	}
	// the timer and its windows, until 1.16.2
	gone := func(id string) bool { return pages[id] == "" }
	maps.DeleteFunc(f.Pins, func(id string, _ bool) bool { return gone(id) })
	maps.DeleteFunc(f.Where, func(id string, _ Frame) bool { return gone(id) })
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

// windowAPI answers what's asked about the window itself, or says it's not for it.
func (a *App) windowAPI(w http.ResponseWriter, r *http.Request, what string) bool {
	if what != "pin" {
		return false
	}
	id := r.URL.Query().Get("win")
	if pages[id] == "" {
		fail(w, 404, "That isn't possible.")
		return true
	}
	a.frames.setPin(id, r.URL.Query().Get("on") == "1")
	a.changed()
	reply(w, 200, map[string]any{})
	return true
}
