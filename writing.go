package main

// The writing boxes: ideas, and a hansei (looking back) for every week.

import (
	"regexp"
	"slices"
	"sync"
	"time"
)

type Idea struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Made int64  `json:"made"`
	At   int64  `json:"at"` // last changed
}

type Hansei struct {
	Well   string `json:"well"`
	Not    string `json:"not"`
	Change string `json:"change"`
	At     int64  `json:"at"`
}

type Writing struct {
	mu     sync.Mutex
	dir    string
	Ideas  []Idea            `json:"ideas"`
	Hansei map[string]Hansei `json:"hansei"` // by the Monday the week starts on
}

func openWriting(dir string) *Writing {
	l := load[struct {
		Ideas  []Idea
		Hansei map[string]Hansei
	}](dir, "writing")
	w := &Writing{dir: dir, Ideas: l.Ideas, Hansei: l.Hansei}
	if w.Ideas == nil {
		w.Ideas = []Idea{}
	}
	if w.Hansei == nil {
		w.Hansei = map[string]Hansei{}
	}
	return w
}

var goodID = regexp.MustCompile(`^[a-z0-9]{6,40}$`)

func (w *Writing) idea(in Idea) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	in.At = time.Now().Unix()
	if i := slices.IndexFunc(w.Ideas, func(x Idea) bool { return x.ID == in.ID }); i >= 0 {
		in.Made = w.Ideas[i].Made
		w.Ideas[i] = in
	} else {
		if in.Made == 0 {
			in.Made = in.At
		}
		w.Ideas = append(w.Ideas, in)
	}
	return saveKept(w.dir, "writing", w)
}

func (w *Writing) drop(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Ideas = slices.DeleteFunc(w.Ideas, func(x Idea) bool { return x.ID == id })
	return saveKept(w.dir, "writing", w)
}

func (w *Writing) week(monday string, h Hansei) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	h.At = time.Now().Unix()
	w.Hansei[monday] = h
	if h.Well == "" && h.Not == "" && h.Change == "" {
		delete(w.Hansei, monday)
	}
	return saveKept(w.dir, "writing", w)
}

func isMonday(s string) bool {
	d, err := time.Parse("2006-01-02", s)
	return err == nil && d.Weekday() == time.Monday
}
