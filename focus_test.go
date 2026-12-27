package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// at makes a clock that stands at a moment of our choosing.
func at(t *testing.T, dir string, now *time.Time) *Clock {
	t.Helper()
	c := openClock(dir)
	c.now = func() time.Time { return *now }
	return c
}

func noon() time.Time { return time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local) }

func (c *Clock) wait(now *time.Time, d time.Duration) {
	for ; d > 0; d -= 10 * time.Second {
		*now = now.Add(min(d, 10*time.Second))
		c.tick()
	}
}

func TestTimer(t *testing.T) {
	now, dir := noon(), t.TempDir()
	c := at(t, dir, &now)
	rang := []string{}
	c.ring = func(p string) {
		if rang = append(rang, p); !c.running() {
			t.Error("may stop before anyone was told")
		}
	}
	if !c.ready() || c.t.Left != usual {
		t.Fatalf("starts at %v", c.t.Left)
	}
	c.do("play", 0)
	c.wait(&now, 10*time.Minute)
	c.do("pause", 0)
	now = now.Add(time.Hour) // a pause isn't work
	c.tick()
	if c.t.Left != 35*60 || c.t.Running {
		t.Fatalf("paused with %v left", c.t.Left)
	}
	c.do("play", 0)
	c.wait(&now, 35*time.Minute)
	if !c.t.Done || c.t.Running || len(rang) != 1 {
		t.Fatalf("not done: %+v %v", c.t, rang)
	}
	e := openClock(dir).log.Entries // as it was saved
	if len(e) != 2 || e[0].Secs != 600 || e[1].Secs != 2100 || e[0].Done || !e[1].Done || e[1].Start != noon().Add(70*time.Minute).Unix() {
		t.Fatalf("wrote %+v", e)
	}
	c.do("play", 0)
	if c.t.Left != usual || !c.t.Running {
		t.Errorf("play after done: %+v", c.t)
	}
	c.wait(&now, 30*time.Second)
	c.do("reset", 0)
	if len(c.log.Entries) != 2 || !c.ready() {
		t.Error("half a minute was written down, or it isn't ready again")
	}
	if c.state()["today"] != 45*60 {
		t.Error("today", c.state()["today"])
	}
}

func TestBreakOnlyWhenAsked(t *testing.T) {
	now := noon()
	c := at(t, t.TempDir(), &now)
	c.do("break", 3600)
	c.do("play", 0)
	c.wait(&now, 45*time.Minute)
	if c.t.Phase != rest || !c.t.Running || c.t.Left != 3600 {
		t.Fatalf("no break: %+v", c.t)
	}
	c.wait(&now, time.Hour)
	if !c.ready() || len(c.log.Entries) != 1 {
		t.Fatalf("after the break: %+v, %v", c.t, c.log.Entries)
	}
	c.do("play", 0)
	c.wait(&now, 45*time.Minute)
	if c.t.Phase != focus || !c.t.Done {
		t.Errorf("a second break nobody asked for: %+v", c.t)
	}
}

func TestLength(t *testing.T) {
	now, dir := noon(), t.TempDir()
	c := at(t, dir, &now)
	if c.length(1800) != nil || c.t.Left != 1800 || c.t.Total != 1800 {
		t.Fatalf("%+v", c.t)
	}
	c.do("play", 0)
	c.wait(&now, 20*time.Minute)
	if c.length(15*60) == nil || c.length(0) == nil || c.length(1e6) == nil {
		t.Error("took a length that can't be")
	}
	c.length(3600) // under way: 40 minutes to go
	c.wait(&now, 39*time.Minute)
	if !c.t.Running {
		t.Fatal("stopped early")
	}
	c.wait(&now, time.Minute)
	if !c.t.Done || c.state()["today"] != 3600 || openClock(dir).t.Length != 3600 {
		t.Errorf("%+v", c.t)
	}
	c.length(37 * 60)
	if c.do("add", 300); c.t.Length != 40*60 {
		t.Error(c.t.Length)
	}
	c.length(37 * 60)
	if c.do("add", -300); c.t.Length != 35*60 {
		t.Error(c.t.Length)
	}
	c.length(3 * 60)
	if c.do("add", -300); c.t.Length != 3*60 {
		t.Error(c.t.Length)
	}
}

func TestProject(t *testing.T) {
	now, dir := noon(), t.TempDir()
	c := at(t, dir, &now)
	c.bringIn("d.csv", []byte(detailed))
	c.do("play", 0)
	c.wait(&now, 5*time.Minute)
	c.project("  star  MAPS ") // forgotten at first: it was that all along
	c.wait(&now, 10*time.Minute)
	c.project("Comets")
	c.wait(&now, 30*time.Minute)
	if !c.t.Done {
		t.Fatalf("changing it moved the end: %+v", c.t)
	}
	got := map[string]int{}
	for _, e := range c.log.Entries {
		if !e.Toggl {
			got[e.Proj] += e.Secs
		}
	}
	if got["Star maps"] != 900 || got["Comets"] != 1800 || len(got) != 2 {
		t.Error(got)
	}
	if p := c.projects(); len(p) != 2 || p[0] != "Star maps" {
		t.Error(p)
	}
	if c = at(t, dir, &now); c.t.Proj != "Comets" {
		t.Error("forgot what is being worked on")
	}
	c.project("")
	c.do("play", 0)
	c.wait(&now, 5*time.Minute)
	c.do("reset", 0)
	if e := c.log.Entries[len(c.log.Entries)-1]; e.Proj != "" {
		t.Error(e)
	}
}

// What 1.1.0 wrote has to stay.
func TestFrom110(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "timer.json"), []byte(`{"phase":"focus","running":false,"done":false,"length":3000,"total":3000,"left":1200,"end":"2026-12-25T07:00:00Z","break":900,"parts":[{"from":"2026-12-25T06:00:00Z","secs":1800}],"from":"2026-12-25T06:00:00Z","beat":"2026-12-25T06:20:00Z","slept":false,"quiet":true}`), 0o600)
	os.WriteFile(filepath.Join(dir, "time.json"), []byte(`{"version":4,"entries":[{"s":1583740800,"n":3600,"p":"Star maps","t":true},{"s":1798156800,"n":2700,"done":true}],"totals":null}`), 0o600)
	c := openClock(dir)
	if len(c.log.Entries) != 2 || c.t.Length != 3000 || c.t.Left != 1200 || len(c.t.Parts) != 1 || c.t.Break != 900 || !c.t.Quiet {
		t.Fatalf("%+v %+v", c.t, c.log)
	}
	c.project("Star maps")
	c.do("reset", 0)
	if e := openClock(dir).log.Entries; len(e) != 3 || e[1].Secs != 1800 && e[2].Secs != 1800 {
		t.Errorf("%+v", e)
	}
}

func TestMoreAndLess(t *testing.T) {
	now := noon()
	c := at(t, t.TempDir(), &now)
	c.do("add", 300)
	if c.t.Length != 50*60 || c.t.Left != 50*60 {
		t.Fatalf("%+v", c.t)
	}
	c.do("play", 0)
	c.wait(&now, 47*time.Minute)
	c.do("add", -300) // only three minutes left
	if c.t.Total != 50*60 {
		t.Error("went below nothing")
	}
	c.do("add", 300)
	c.wait(&now, 8*time.Minute)
	if !c.t.Done || c.log.Entries[0].Secs != 55*60 || c.t.Length != 50*60 {
		t.Errorf("%+v %+v", c.t, c.log.Entries)
	}
}

func TestComputerSleepsOrStops(t *testing.T) {
	now, dir := noon(), t.TempDir()
	c := at(t, dir, &now)
	c.do("play", 0)
	c.wait(&now, 10*time.Minute)
	now = now.Add(8 * time.Hour)
	c.tick()
	if c.t.Running || !c.t.Slept || c.t.Left < 35*60 || c.t.Left > 35*60+20 {
		t.Fatalf("asleep: %+v", c.t)
	}
	c.do("play", 0)
	c.wait(&now, 5*time.Minute)
	c = at(t, dir, &now) // the power went off
	if c.t.Running || !c.t.Slept || c.t.Left < 30*60 || c.t.Left > 30*60+40 {
		t.Fatalf("shut down: %+v", c.t)
	}
}

const detailed = "\xEF\xBB\xBF" + `"Description","Duration","Member","Email","Project","Tags","Start date","Start time","Stop date","Stop time"
"-","0:25:00","Vega","vega@example.com","Star maps","-","2020-03-10","23:50:40","2020-03-11","00:15:40"
"Comet notes","1:00:00","Vega","vega@example.com","-","-","2020-03-09","08:00:00","2020-03-09","09:00:00"
"Comet notes","1:00:00","Vega","vega@example.com","-","-","2020-03-09","08:00:00","2020-03-09","09:00:00"
`

func TestTogglDetailed(t *testing.T) {
	now, dir := noon(), t.TempDir()
	c := at(t, dir, &now)
	c.log.Entries = []Entry{{Start: 1583740800, Secs: 100}} // Terra Nova's own
	got, err := c.bringIn("detailed.csv", []byte(detailed))
	if err != nil || got.New != 2 || got.Twins != 1 || got.Secs != 5100 || got.From != "2020-03-09" || got.To != "2020-03-10" {
		t.Fatalf("%+v %v", got, err)
	}
	if got, _ = c.bringIn("the same (1).csv", []byte(detailed)); got.New != 0 || got.Known != 2 || len(c.log.Entries) != 4 {
		t.Errorf("counted twice: %+v, %d", got, len(c.log.Entries))
	}
	e := c.log.Entries[3]
	if want := time.Date(2020, 3, 10, 23, 50, 40, 0, time.Local).Unix(); e.Start != want || e.Proj != "Star maps" || e.Desc != "" {
		t.Errorf("%+v", e)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "time.json"))
	if len(b) == 0 || strings.Contains(string(b), "vega") || strings.Contains(string(b), "Vega") {
		t.Error("the name or e-mail address was kept")
	}
	c.forgetToggl()
	if len(c.log.Entries) != 1 {
		t.Error("not forgotten, or too much")
	}
}

func TestTogglSummary(t *testing.T) {
	now := noon()
	c := at(t, t.TempDir(), &now)
	const sum = "Project,Description,Duration,Duration %\nStar maps,Tracing,120:30:00,80.00%\nWithout project,Tea,30:00:00,20.00%\n"
	name := "TogglTrack_Report_Summary_report_from_01_01_2020_to_12_31_2020.csv"
	if got, err := c.bringIn(name, []byte(sum)); err != nil || got.Secs != 150*3600+1800 || got.From != "2020-01-01" || got.To != "2020-12-31" || got.Dated {
		t.Fatalf("%+v %v", got, err)
	}
	c.bringIn(name, []byte(sum))
	c.bringIn("Summary_from_03_01_2020_to_03_31_2020.csv", []byte("Project,Description,Duration\nStar maps,Tracing,1:00:00\n"))
	left := func() (n int) {
		for _, u := range c.log.leftover() {
			n += u.Secs
		}
		return
	}
	if left() != 150*3600+1800 {
		t.Errorf("%d", left())
	}
	// the days of the same year arrive: the year stays as long as it was
	c.bringIn("d.csv", []byte(detailed))
	if left() != 150*3600+1800-8700 {
		t.Errorf("counts twice: %d", left())
	}
	if _, err := c.bringIn("Summary_from_06_01_2020_to_06_30_2021.csv", []byte(sum)); err == nil {
		t.Error("took a summary that half overlaps")
	}
	if _, err := c.bringIn("hours.csv", []byte(sum)); err == nil {
		t.Error("made up dates")
	}
}

func TestLoggedTwice(t *testing.T) {
	in := []Entry{{Start: 1000, Secs: 2700}, {Start: 1008, Secs: 2700, Proj: "Star maps"}, // twice: the one with a project
		{Start: 5000, Secs: 600, Proj: "a"}, {Start: 5060, Secs: 600, Proj: "a"}, // twice
		{Start: 9000, Secs: 600}, {Start: 9061, Secs: 600}, // only overlapping
		{Start: 20000, Secs: 20}, {Start: 20030, Secs: 20}} // one after the other
	twins(in)
	got := ""
	for _, e := range in {
		got += map[bool]string{true: "x", false: "."}[e.Twin]
	}
	if got != "x..x...." {
		t.Error(got)
	}
}

func TestTogglJSON(t *testing.T) {
	for name, s := range map[string]string{
		"entries": `[{"id":1,"description":"a","start":"2024-05-01T10:00:00Z","stop":"2024-05-01T11:00:00Z","duration":3600},{"id":2,"start":"2024-05-02T10:00:00Z","duration":-1714644000}]`,
		"report":  `[{"description":"a","project_name":"p","time_entries":[{"id":1,"seconds":3600,"start":"2024-05-01T12:00:00+02:00","stop":"2024-05-01T13:00:00+02:00"}]}]`,
		"old":     `{"total_count":1,"data":[{"id":1,"description":"a","start":"2024-05-01T10:00:00+00:00","end":"2024-05-01T11:00:00+00:00","dur":3600000,"project":"p"}]}`,
	} {
		e, _, err := readToggl(name, []byte(s))
		if err != nil || len(e) != 1 || e[0].Secs != 3600 || e[0].Start != 1714557600 || e[0].Desc != "a" {
			t.Errorf("%s: %+v %v", name, e, err)
		}
	}
}

func TestDatesAndLengths(t *testing.T) {
	for _, c := range []struct{ in, want string }{{"03/14/2024", "2024-03-14"}, {"14/03/2024", "2024-03-14"}, {"14.03.2024", "2024-03-14"}, {"2024-03-14", "2024-03-14"}, {"3/4/2024", "2024-03-04"}} {
		d, clock, ok := moment(dateLayout([]string{c.in}), c.in, "9:05 PM")
		if !ok || !clock || d.Format("2006-01-02 15:04") != c.want+" 21:05" {
			t.Error(c.in, d, ok)
		}
	}
	for in, want := range map[string]int{"1:02:03": 3723, "120:00:00": 432000, "0:45": 2700, "1.25": 4500, "1 h 20 min": 4800, "45 min": 2700} {
		if n, ok := length(in); !ok || n != want {
			t.Error(in, n, ok)
		}
	}
	if _, ok := length("soon"); ok {
		t.Error("read a word as a length")
	}
}

func TestWritingIsKept(t *testing.T) {
	dir := t.TempDir()
	w := openWriting(dir)
	if err := w.idea(Idea{ID: "abc123", Text: "A map of tides"}); err != nil {
		t.Fatal(err)
	}
	w.week("2026-03-09", Hansei{Well: "Finished"})
	w.idea(Idea{ID: "abc123", Text: "A map of tides, in blue"})
	if w = openWriting(dir); len(w.Ideas) != 1 || w.Ideas[0].Text != "A map of tides, in blue" || w.Ideas[0].Made == 0 || w.Hansei["2026-03-09"].Well != "Finished" {
		t.Fatalf("%+v", w)
	}
	os.WriteFile(filepath.Join(dir, "writing.json"), []byte("{oops"), 0o600)
	if w = openWriting(dir); len(w.Ideas) != 1 {
		t.Error("the copy wasn't used")
	}
	if all, _ := filepath.Glob(filepath.Join(dir, "writing damaged*")); len(all) != 1 {
		t.Error("the damaged file is gone")
	}
	if isMonday("2026-03-10") || !isMonday("2026-03-09") {
		t.Error("Mondays")
	}
}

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
	if pageOf(edgeClass, "Timer · Terra Nova - Microsoft Edge") != "" {
		t.Error("took a browser tab for a window")
	}
}

func TestChime(t *testing.T) {
	if b := chime(); string(b[:4]) != "RIFF" || len(b) != 44+44100*5*2 {
		t.Error(len(b))
	}
}

func TestSounds(t *testing.T) {
	a := newApp(t.TempDir(), "")
	for _, id := range noises[1:] {
		if id == "bells" {
			continue // only single ones
		}
		if _, err := webFS.ReadFile("web/sounds/" + id + ".ogg"); err != nil {
			t.Error(err)
		}
	}
	ask := func(q string) {
		v, _ := url.ParseQuery(q)
		w := httptest.NewRecorder()
		if a.songAPI(w, v); w.Code != 200 {
			t.Fatal(q, w.Body)
		}
	}
	a.clock.do("play", 0)
	if a.song.playing {
		t.Error("playing nothing")
	}
	a.clock.do("pause", 0)
	ask("do=on&id=rain")
	ask("do=volume&id=rain&n=30")
	if !a.song.playing {
		t.Error("what was just turned on can't be heard")
	}
	ask("do=pause")
	a.clock.do("play", 0)
	if !a.song.playing {
		t.Error("didn't start with the timer")
	}
	a.clock.do("pause", 0)
	if a.song.playing {
		t.Error("didn't stop with the timer")
	}
	ask("do=timed&n=0")
	a.clock.do("play", 0)
	if a.song.playing {
		t.Error("followed the timer all the same")
	}
	if s := openSong(a.song.dir); !s.On["rain"] || s.Volume["rain"] != 30 || s.Volume["fire"] != 50 || !s.Alone {
		t.Errorf("not remembered: %+v", s)
	}
}

// The timer is off until someone turns it on, and turning it off again leaves nothing going unseen.
func TestTimerSwitch(t *testing.T) {
	d := t.TempDir()
	a := newApp(d, "")
	if a.choices.timer() || !strings.Contains(string(a.state()), `"timerOn":false`) {
		t.Fatal("on for someone new")
	}
	if c, _ := post(t, a, "use-timer?on=1", nil); c != 200 || !openChoices(d).timer() {
		t.Fatal("not kept", c)
	}
	a.choices.setLooks(false)
	a.clock.do("play", 0)
	a.song.playing = true
	if c, _ := post(t, a, "use-timer?on=0", nil); c != 200 || a.clock.running() || a.song.playing {
		t.Fatal("something goes on", c)
	}
	if c := openChoices(d); c.timer() || c.looks() {
		t.Fatal("the switches got mixed up")
	}
}
