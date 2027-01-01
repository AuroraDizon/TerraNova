package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	for id, title := range pages {
		file := map[string]string{"main": "index"}[id]
		if file == "" {
			file = id
		}
		if b, _ := webFS.ReadFile("web/" + file + ".html"); !strings.Contains(string(b), "<title>"+title+"</title>") {
			t.Errorf("web/%s.html needs the title %q: it's how its window is found", file, title)
		}
	}
	if pageOf(edgeClass, "Solarium - Microsoft Edge") != "" {
		t.Error("took a browser tab for a window")
	}
}

// Solarium had a focus timer until 1.16.2. What someone worked and wrote with it stays on the disk as it was.
func TestTimerIsGone(t *testing.T) {
	d := t.TempDir()
	old := map[string]string{"time.json": `{"version":1,"entries":[{"s":1,"n":60,"p":"Comet"}]}`, "writing.json": `{"ideas":[{"id":"abc123","text":"A map of tides"}]}`, "timer.json": `{"phase":"focus","running":true}`,
		"settings.json": `{"noChecks":true,"timer":true,"linger":true}`, "windows.json": `{"pins":{"timer":true,"main":true},"where":{"timer":{"X":1,"Y":2,"W":400,"H":640}}}`}
	for f, s := range old {
		os.WriteFile(filepath.Join(d, f), []byte(s), 0o600)
	}
	a := newApp(d, "")
	if a.choices.looks() || !a.frames.pin("main") {
		t.Error("the other settings are lost")
	}
	a.choices.setLooks(true)
	a.frames.setPin("main", false)
	for _, f := range []string{"time.json", "writing.json", "timer.json"} {
		if b, _ := os.ReadFile(filepath.Join(d, f)); string(b) != old[f] {
			t.Errorf("%s was touched: %s", f, b)
		}
	}
	for _, what := range []string{"timer?do=play", "use-timer?on=1", "time", "song?do=play", "writing", "pop?win=timer", "pin?win=timer&on=1"} {
		if c, _ := post(t, a, what, nil); c != 404 {
			t.Errorf("%s still answers: %d", what, c)
		}
	}
	a.seen = a.seen.Add(-1e12)
	if !a.idle() {
		t.Error("something keeps it going after its window closed")
	}
	if s := strings.ReplaceAll(string(a.state()), "focus timer and statistics", ""); strings.Contains(s, "imer") { // Terra Nova's has one
		t.Error("the window still hears of a timer")
	}
}
