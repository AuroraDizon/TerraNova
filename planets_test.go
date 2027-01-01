package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// before is a folder that an older version was used with.
func before(t *testing.T) string {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "last-version"), []byte("1.2.0"), 0o600)
	return d
}

func order(a *App) string {
	var s []string
	for _, p := range a.planets.all() {
		n := p.title()
		if p.At != "" {
			n += "@" + p.At
		}
		s = append(s, n)
	}
	return strings.Join(s, ", ")
}

func post(t *testing.T, a *App, what string, body []byte) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	a.api(w, httptest.NewRequest("POST", "/api/"+what, bytes.NewReader(body)), strings.SplitN(what, "?", 2)[0])
	var j map[string]any
	json.Unmarshal(w.Body.Bytes(), &j)
	return w.Code, j
}

func paint(c color.Color, w, h int, in image.Rectangle) []byte {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := in.Min.Y; y < in.Max.Y; y++ {
		for x := in.Min.X; x < in.Max.X; x++ {
			m.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

func TestPlanets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses the stand-ins")
	}
	d, data := t.TempDir(), before(t)
	t.Setenv("TERRANOVA_TEST", filepath.Join(d, "none"))
	t.Setenv("TERRANOVA_PROGRAMS", d)
	comet := put(t, filepath.Join(d, "Comet Quest - Shortcut.lnk"), "x", 0)
	os.WriteFile(comet+".png", paint(color.NRGBA{20, 60, 220, 255}, 256, 256, image.Rect(0, 0, 60, 60)), 0o600)
	put(t, filepath.Join(d, "Rocket.url"), "[InternetShortcut]\nURL=steam://rungameid/1", 0)
	put(t, filepath.Join(d, "Shop.url"), "[InternetShortcut]\r\nURL=https://example.com", 0)
	put(t, filepath.Join(d, "Uninstall Rocket.lnk"), "x", 0)
	put(t, filepath.Join(d, "notes.txt"), "x", 0)

	a := newApp(data, "")
	const first = "Sol Light@sun, Mercury, Solarium, Luna@earth, Planet X"
	if order(a) != first {
		t.Fatal(order(a))
	}
	_, j := post(t, a, "programs", nil)
	ids := map[string]string{}
	for _, p := range j["programs"].([]any) {
		ids[p.(map[string]any)["name"].(string)] = p.(map[string]any)["id"].(string)
	}
	if len(ids) != 2 || ids["Comet Quest"] == "" || ids["Rocket"] == "" {
		t.Fatal(ids)
	}
	_, j = post(t, a, "add?program="+ids["Comet Quest"], nil)
	id := j["id"].(string)
	p, _ := a.planets.get(id)
	if p.Name != "Comet Quest" || p.Path != comet || p.Ring != "blue" || !p.Fill || p.Light {
		t.Fatalf("%+v", p)
	}
	b, _ := os.ReadFile(a.planets.picture(p.Pic))
	if c, _ := png.DecodeConfig(bytes.NewReader(b)); c.Width != 60 { // the empty edge is gone
		t.Error(c)
	}

	// a page can't say what to run: only what's in the list or was chosen in Windows
	t.Setenv("TERRANOVA_PICK", "")
	if _, j := post(t, a, "add?program="+url.QueryEscape(comet), nil); j["cancelled"] != true {
		t.Error(j)
	}
	t.Setenv("TERRANOVA_PICK", filepath.Join(d, "notes.txt"))
	if c, _ := post(t, a, "add", nil); c != 400 {
		t.Error("a text file was taken")
	}

	// a dark logo gets a light disc, and the old picture goes
	if c, j := post(t, a, "picture?id="+id, paint(color.Black, 100, 100, image.Rect(10, 40, 90, 50))); c != 200 {
		t.Fatal(j)
	}
	q, _ := a.planets.get(id)
	if !q.Light || q.Fill || q.Ring != "blue" || isFile(a.planets.picture(p.Pic)) {
		t.Errorf("%+v", q)
	}
	for _, bad := range [][]byte{nil, []byte("nonsense"), paint(color.Black, 9, 9, image.Rectangle{}), paint(color.Black, 1025, 1, image.Rect(0, 0, 9, 1))} {
		if c, _ := post(t, a, "picture?id="+id, bad); c != 400 {
			t.Error("took a bad picture")
		}
	}

	// places
	for _, c := range []struct {
		what string
		code int
		want string
	}{
		{"place?id=" + id + "&at=sun", 200, "Comet Quest@sun, Mercury, Solarium, Luna@earth, Planet X, Sol Light"},
		{"place?id=earth&at=sun", 400, ""},
		{"place?id=earth&at=mercury", 400, ""},
		{"place?id=planet-x&at=luna", 400, ""}, // no moons of moons
		{"place?id=planet-x&at=planet-x", 400, ""},
		{"place?id=planet-x&at=mercury", 200, "Comet Quest@sun, Mercury, Solarium, Luna@earth, Planet X@mercury, Sol Light"},
		{"step?id=sol-light&by=-1", 200, "Comet Quest@sun, Sol Light, Solarium, Luna@earth, Planet X@mercury, Mercury"},
		{"step?id=mercury&by=-1", 200, "Comet Quest@sun, Mercury, Solarium, Luna@earth, Planet X@mercury, Sol Light"},
		{"remove?id=mercury", 200, "Comet Quest@sun, Solarium, Luna@earth, Planet X, Sol Light"},
		{"remove?id=earth", 400, ""},
		{"remove?id=" + id, 200, "Solarium, Luna@earth, Planet X, Sol Light"},
		{"add?app=mercury", 200, "Solarium, Luna@earth, Planet X, Sol Light, Mercury"},
		{"add?app=mercury", 400, ""},
		{"ring?id=luna&color=pink", 400, ""},
		{"open?id=earth", 404, ""},
	} {
		was := order(a)
		if c.want == "" {
			c.want = was
		}
		if code, j := post(t, a, c.what, nil); code != c.code || order(a) != c.want {
			t.Fatalf("%s: %d %v\n%s\n%s", c.what, code, j, order(a), c.want)
		}
	}
	if left, _ := os.ReadDir(filepath.Join(data, "pictures")); len(left) != 0 {
		t.Error("pictures left behind", left)
	}
	if order(newApp(data, "")) != order(a) {
		t.Error("not the same next time")
	}

	// names, and one of ours that becomes something else (Luna goes round it still)
	post(t, a, "place?id=luna&at=planet-x", nil)
	post(t, a, "name?id=planet-x", []byte("  Game\n night "))
	if p, _ := a.planets.get("planet-x"); p.Name != "Game night" {
		t.Error(p)
	}
	if c, _ := post(t, a, "name?id=planet-x", []byte(strings.Repeat("x", 33))); c != 400 {
		t.Error("too long a name")
	}
	t.Setenv("TERRANOVA_PICK", comet)
	_, j = post(t, a, "choose?id=planet-x", nil)
	if n, _ := a.planets.get(j["id"].(string)); n.Name != "Game night" || n.Path != comet || kindOf(n.ID) != nil {
		t.Errorf("%+v", n)
	}
	if m, _ := a.planets.get("luna"); m.At != j["id"] {
		t.Error(m)
	}
	_, j = post(t, a, "choose?id=mercury", nil)
	if n, _ := a.planets.get(j["id"].(string)); n.Name != "Comet Quest" {
		t.Errorf("%+v", n)
	}
	// another copy of the same app stays that app
	t.Setenv("TERRANOVA_PICK", put(t, filepath.Join(d, "Luna (2).exe"), "Luna", 0))
	if post(t, a, "choose?id=luna", nil); !a.store.get("luna").Picked {
		t.Error(a.store.get("luna"))
	}
	if c, _ := post(t, a, "add", nil); c != 400 {
		t.Error("Luna twice")
	}
}

func TestFullSky(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses the stand-ins")
	}
	a := newApp(before(t), "")
	t.Setenv("TERRANOVA_PICK", put(t, filepath.Join(t.TempDir(), "Star.exe"), "x", 0))
	n := 0
	for ; n < 99; n++ {
		if c, _ := post(t, a, "add", nil); c != 200 {
			break
		}
	}
	all := a.planets.all()
	if count(all, "") != maxOnRing || len(all) != 2+count(all, earth)+maxOnRing*(1+maxMoons) {
		t.Error(n, count(all, ""), len(all))
	}
	for _, p := range all {
		if p.At == "" && p.ID != earth && count(all, p.ID) != maxMoons {
			t.Error(p.ID, count(all, p.ID))
		}
	}
	// its moons get rings when a planet goes
	if post(t, a, "remove?id=mercury", nil); count(a.planets.all(), "") != maxOnRing-1+maxMoons {
		t.Error(count(a.planets.all(), ""))
	}
}

func TestOddPlanets(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"planets":[{"id":"a","name":"A","at":"b"},{"id":"b","name":"B","at":"a"},{"id":"a"},{"id":""},{"id":"c","name":"C","at":"sun"},{"id":"d","name":"D","at":"sun"},{"id":"earth","at":"sun"}]}`), 0o600)
	if got := order(newApp(d, "")); got != "A, B@a, C@sun, D, Solarium" {
		t.Error(got)
	}
	os.WriteFile(filepath.Join(d, "last-version"), nil, 0o600)
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"pla`), 0o600)
	if a := newApp(d, ""); len(a.planets.all()) != 5 {
		t.Error(order(a))
	}
}

func TestSystems(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses the stand-ins")
	}
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"planets":[{"id":"sol-light","at":"sun"},{"id":"mercury","name":"Shell"},{"id":"earth"},{"id":"luna","at":"mercury"}]}`), 0o600) // from 1.3.0
	a := newApp(d, "")
	const first = "Sol Light@sun, Shell, Solarium, Luna@mercury"
	if order(a) != first {
		t.Fatal(order(a))
	}
	do := func(what, body string, code int) map[string]any {
		t.Helper()
		c, j := post(t, a, what, []byte(body))
		if c != code {
			t.Fatal(what, c, j)
		}
		return j
	}
	do("system-remove?id=first", "", 400) // the only one
	games := do("system-new", "", 200)["id"].(string)
	if order(a) != "Solarium" {
		t.Error(order(a))
	}
	do("system-name?id="+games, " Games ", 200)
	do("system-name?id="+games, "  ", 400)
	do("add?app=mercury", "", 200) // the same app may be in both
	do("system-go?id=first", "", 200)
	if order(a) != first {
		t.Error(order(a))
	}
	do("send?id=mercury&to="+games, "", 400) // there already
	do("send?id=earth&to="+games, "", 400)
	do("send?id=luna&to=nowhere", "", 400)
	do("send?id=sol-light&to="+games, "", 200)

	// a planet's picture goes along, and one system can show another's sun
	if c, j := post(t, a, "picture?id=luna", paint(color.White, 50, 50, image.Rect(0, 0, 50, 50))); c != 200 {
		t.Fatal(j)
	}
	l, _ := a.planets.get("luna")
	do("send?id=luna&to="+games, "", 200)
	if !isFile(a.planets.picture(l.Pic)) || order(a) != "Shell, Solarium" {
		t.Error(order(a))
	}
	do("system-go?id="+games, "", 200)
	do("place?id=luna&at=sun", "", 200)
	see := func(pic string) int {
		w := httptest.NewRecorder()
		a.api(w, httptest.NewRequest("GET", "/api/planet-picture?v="+url.QueryEscape(pic), nil), "planet-picture")
		return w.Code
	}
	do("system-go?id=first", "", 200)
	if got := a.systemState()[1]; got["pic"] != "/api/planet-picture?v="+l.Pic || got["name"] != "Games" || got["count"] != 3 {
		t.Error(got)
	}
	if see(l.Pic) != 200 || see("../planets.json") != 404 || see("") != 404 {
		t.Error("pictures", see(l.Pic), see("../planets.json"))
	}

	// a logo of its own
	if c, j := post(t, a, "system-picture?id="+games, paint(color.NRGBA{200, 20, 20, 255}, 50, 50, image.Rect(0, 0, 50, 50))); c != 200 {
		t.Fatal(j)
	}
	if got := a.systemState()[1]; got["ring"] != "red" || got["ownPicture"] != false {
		t.Error(got)
	}
	b := newApp(d, "") // next time
	if x, y := b.planets.everything(), a.planets.everything(); order(b) != order(a) || len(x.Systems) != 2 || x.Systems[1].Look != y.Systems[1].Look || x.Now != "first" {
		t.Error(x)
	}
	do("system-remove?id="+games, "", 200)
	if left, _ := os.ReadDir(filepath.Join(d, "pictures")); len(left) != 0 {
		t.Error("pictures left behind", left)
	}
	do("system-remove?id=first", "", 400)
	for n := 1; n < maxSystems; n++ {
		do("system-new", "", 200)
	}
	do("system-new", "", 400)
}

// Someone who had an older version and never changed a planet keeps the first four, also the second time.
func TestNeverChanged(t *testing.T) {
	d := t.TempDir()
	put(t, filepath.Join(d, "last-version"), "1.4.0", 0)
	for _, v := range []string{"1.5.0", "1.6.0", "1.7.0"} {
		if l := openPlanets(d).all(); find(l, "sol-light") < 0 || len(l) != 5 {
			t.Fatalf("%s: %+v", v, l)
		}
		put(t, filepath.Join(d, "last-version"), v, 0)
	}
}

// Europa joins our other apps once, and stays away when it's removed.
func TestJoins(t *testing.T) {
	d := t.TempDir()
	const mine = `{"systems":[{"id":"w","name":"Work","planets":[{"id":"earth"},{"id":"x","name":"X","path":"/x"}]},{"id":"m","name":"Mine","planets":[{"id":"sol-light","at":"sun"},{"id":"earth"},{"id":"luna","name":"Clock","at":"earth"}]}],"now":"w","packs":["other"]}`
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(mine), 0o600)
	s := openPlanets(d)
	names := func(l []Planet) (out string) {
		for _, p := range l {
			out += p.title() + "@" + p.At + " "
		}
		return
	}
	if err := s.joins("europa", "/e"); err != nil {
		t.Fatal(err)
	}
	u := openPlanets(d).everything()
	if got := names(u.Systems[1].Planets); got != "Sol Light@sun Solarium@ Clock@earth Europa@ " || len(u.Systems[0].Planets) != 2 || u.Now != "w" || len(u.Packs) != 2 {
		t.Fatalf("%s %+v", got, u)
	}
	s.changeAll(func(u *universe) error { u.Now = "m"; return nil })
	if err := s.remove("europa"); err != nil {
		t.Fatal(err)
	}
	if s = openPlanets(d); s.joins("europa", "/e") != nil || find(s.all(), "europa") >= 0 {
		t.Error("it came back")
	}
	// nobody's placeholders make way for it
	n := openPlanets(t.TempDir())
	if n.joins("europa", "/e"); find(n.all(), "europa") >= 0 || len(n.all()) != 6 {
		t.Error(names(n.all()))
	}
}

func TestSomeoneNew(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses the stand-ins")
	}
	d := t.TempDir()
	newApp(d, "")
	a := newApp(d, "") // closed without touching anything: still new
	l := a.planets.all()
	if !a.planets.everything().Welcome || len(l) != 6 || l[0].At != inMiddle || count(l, "") != 4 || find(l, "sol-light") >= 0 {
		t.Fatal(order(a))
	}
	for _, p := range l {
		if p.ID != earth && (!p.placeholder() || !isIcon(p.Icon) || p.title() != vacant) {
			t.Errorf("%+v", p)
		}
	}
	if p, _ := a.planets.get(earth); p.Icon != "sol-earth" { // a planet like the others, not our logo
		t.Errorf("%+v", p)
	}
	_, gone := a.planetState()
	if len(gone) != 0 { // our own apps aren't offered to someone who doesn't have them
		t.Error(gone)
	}
	do := func(what, body string, code int) map[string]any {
		t.Helper()
		c, j := post(t, a, what, []byte(body))
		if c != code {
			t.Fatal(what, c, j)
		}
		return j
	}
	// an app for a placeholder: its name comes along, the chosen planet stays
	w := filepath.Join(t.TempDir(), "Comet Quest.exe")
	put(t, w, "x", 0)
	t.Setenv("TERRANOVA_PICK", w)
	do("choose?id="+l[1].ID, "", 200)
	if p, _ := a.planets.get(l[1].ID); p.Name != "Comet Quest" || p.Icon != l[1].Icon || p.Path != w {
		t.Errorf("%+v", p)
	}
	do("name?id="+l[4].ID, "Game night", 200) // the text was changed first
	do("choose?id="+l[4].ID, "", 200)
	if p, _ := a.planets.get(l[4].ID); p.Name != "Game night" {
		t.Errorf("%+v", p)
	}
	// planets to choose from, with a ring or without
	do("icon?id="+l[5].ID+"&name=ice-blue", "", 200)
	do("ring?id="+l[5].ID+"&color=gold", "", 200)
	if p, _ := a.planets.get(l[5].ID); p.Icon != "ice-blue" || p.Ring != "gold" {
		t.Errorf("%+v", p)
	}
	do("icon?id="+l[5].ID+"&name=../sun", "", 400)
	do("ring?id="+l[5].ID+"&color=", "", 200)
	do("picture?id="+l[5].ID, string(paint(color.White, 40, 40, image.Rect(0, 0, 40, 40))), 200)
	if p, _ := a.planets.get(l[5].ID); p.Icon != "" || p.Pic == "" {
		t.Errorf("%+v", p)
	}
	do("icon?id="+l[5].ID+"&name=ice-blue", "", 200)
	if left, _ := os.ReadDir(filepath.Join(d, "pictures")); len(left) != 0 {
		t.Error("pictures left behind", left)
	}
	// a program that is one of ours becomes that
	t.Setenv("TERRANOVA_PICK", put(t, filepath.Join(d, "Luna.exe"), "Luna", 0))
	if j := do("choose?id="+l[3].ID, "", 200); j["id"] != "luna" {
		t.Error(j)
	}
	if p, _ := a.planets.get("luna"); p.At != earth {
		t.Errorf("%+v", p)
	}
	do("system-fill?id=first", "", 200) // no placeholders any more; what has an app stays
	do("welcome", "", 200)
	if order(a) != "Comet Quest, Solarium, Luna@earth, Game night" {
		t.Error(order(a))
	}
	do("system-fill?id=first&with=placeholders", "", 400)
	id := do("system-new?with=placeholders", "", 200)["id"].(string)
	if len(a.planets.all()) != 6 {
		t.Error(order(a))
	}
	do("system-fill?id="+id, "", 200)
	if order(a) != "Solarium" {
		t.Error(order(a))
	}
	do("system-fill?id="+id+"&with=placeholders", "", 200)
	if len(a.planets.all()) != 6 || a.planets.everything().Welcome {
		t.Error(order(a))
	}
}

// Pallas goes right behind the Earth, and a planet that was made for it by hand becomes it.
func TestPallasJoins(t *testing.T) {
	names := func(l []Planet) (out string) {
		for _, p := range l {
			out += p.ID + "/" + p.Name + "@" + p.At + " "
		}
		return
	}
	for mine, want := range map[string]string{
		`{"id":"sol-light","at":"sun"},{"id":"mercury"},{"id":"earth"},{"id":"luna","at":"earth"},{"id":"europa"}`:                                     "sol-light/@sun mercury/@ earth/@ pallas/@ luna/@earth europa/@ ",
		`{"id":"mercury"},{"id":"q","name":"Pallas","path":"X:/P/Pallas.exe","pic":"a.png"},{"id":"earth"},{"id":"m","name":"M","path":"/m","at":"q"}`: "mercury/@ pallas/@ earth/@ m/M@pallas ",
		`{"id":"mercury"},{"id":"earth"},{"id":"q","name":"My voice","path":"x:/p/pallas.exe","at":"earth","icon":"moon-pearl"}`:                       "mercury/@ earth/@ pallas/My voice@earth ",
	} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[`+mine+`]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		if err := s.joins("pallas", "X:/P/Pallas.exe"); err != nil {
			t.Fatal(err)
		}
		if got := names(openPlanets(d).all()); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
}

// Jupitoria takes Europa's ring, and Europa goes round it; elsewhere it gets a ring of its own.
func TestJupitoriaJoins(t *testing.T) {
	names := func(l []Planet) (out string) {
		for _, p := range l {
			out += p.ID + "@" + p.At + " "
		}
		return
	}
	for mine, want := range map[string]string{
		`{"id":"earth"},{"id":"pallas"},{"id":"europa","name":"Music"},{"id":"planet-x"}`: "earth@ pallas@ jupitoria@ europa@jupitoria planet-x@ ",
		`{"id":"earth"},{"id":"europa","at":"earth"},{"id":"planet-x"}`:                   "earth@ europa@earth planet-x@ jupitoria@ ",
		`{"id":"earth"},{"id":"europa"},{"id":"m","path":"/m","at":"europa"}`:             "earth@ europa@ m@europa jupitoria@ ",
		`{"id":"earth"},{"id":"q","path":"X:/J/Jupitoria.exe"},{"id":"europa"}`:           "earth@ jupitoria@ europa@ ",
	} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[`+mine+`]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		if err := s.joins("jupitoria", "X:/J/Jupitoria.exe"); err != nil {
			t.Fatal(err)
		}
		if got := names(openPlanets(d).all()); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		s.remove("jupitoria")
		if s.joins("jupitoria", "X:/J/Jupitoria.exe"); find(s.all(), "jupitoria") >= 0 {
			t.Error("it came back")
		}
	}
}

// Plutonia goes just inside Planet X, wherever that is; without Planet X on a ring it's the outermost.
func TestPlutoniaJoins(t *testing.T) {
	names := func(l []Planet) (out string) {
		for _, p := range l {
			out += p.ID + "@" + p.At + " "
		}
		return
	}
	for mine, want := range map[string]string{
		`{"id":"earth"},{"id":"jupitoria"},{"id":"europa","at":"jupitoria"},{"id":"planet-x"}`: "earth@ jupitoria@ europa@jupitoria plutonia@ planet-x@ ",
		`{"id":"mercury"},{"id":"earth"},{"id":"planet-x","at":"earth"}`:                       "mercury@ earth@ planet-x@earth plutonia@ ",
		`{"id":"mercury"},{"id":"earth"}`:                                                      "mercury@ earth@ plutonia@ ",
		`{"id":"q","path":"X:/P/Plutonia.exe"},{"id":"earth"},{"id":"planet-x"}`:               "plutonia@ earth@ planet-x@ ",
	} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[`+mine+`]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		if err := s.joins("plutonia", "X:/P/Plutonia.exe"); err != nil {
			t.Fatal(err)
		}
		if got := names(openPlanets(d).all()); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		s.remove("plutonia")
		if s.joins("plutonia", "X:/P/Plutonia.exe"); find(s.all(), "plutonia") >= 0 {
			t.Error("it came back")
		}
	}
}

// Neptuna goes just inside Plutonia and Tempest round it; those that a pack made before become ours and keep their places.
func TestNeptunaJoins(t *testing.T) {
	for mine, want := range map[string]string{
		`{"id":"mercury"},{"id":"earth"},{"id":"plutonia"},{"id":"planet-x"}`:                                  "mercury@ earth@ neptune@ plutonia@ planet-x@ tempest@neptune ",
		`{"id":"mercury"},{"id":"earth"},{"id":"planet-x"}`:                                                    "mercury@ earth@ neptune@ planet-x@ tempest@neptune ",
		`{"id":"mercury"},{"id":"earth"}`:                                                                      "mercury@ earth@ neptune@ tempest@neptune ",
		`{"id":"earth"},{"id":"q","name":"Neptune","path":"X:/P/Neptune.exe"},{"id":"m","path":"/m","at":"q"}`: "earth@ neptune@ m@neptune tempest@neptune ",
		`{"id":"earth"},{"id":"neptune","name":"Neptunia","path":"https://example.com","app":"Neptune","pic":"n.png","fill":true,"own":true},{"id":"tempest","name":"Pen","at":"neptune","app":"Tempest","pic":"t.png","own":true},{"id":"mercury"}`: "earth@ neptune@ Pen:tempest@neptune mercury@ ",
	} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[`+mine+`]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		if err := s.joins("neptune", "X:/P/Neptune.exe"); err != nil {
			t.Fatal(err)
		}
		if err := s.joins("tempest", "X:/P/Tempest.exe"); err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, p := range openPlanets(d).all() {
			if p.Name != "" {
				got += p.Name + ":"
			}
			got += p.ID + "@" + p.At + " "
			if kindOf(p.ID) != nil && (p.App != "" || p.Path != "" || p.Pic != "") {
				t.Error("still from the pack:", p)
			}
		}
		if got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		s.remove("tempest")
		if s.joins("tempest", "X:/P/Tempest.exe"); find(s.all(), "tempest") >= 0 {
			t.Error("it came back")
		}
	}
}

// Terra Nova has a ring, until somebody chooses another or none; the rest are bare, as on the website.
func TestUsualRings(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[{"id":"venus"},{"id":"earth"},{"id":"mars"},{"id":"jupitoria","ring":"gold"},{"id":"terra-nova"}]}],"now":"m"}`), 0o600)
	a := &App{planets: openPlanets(d)}
	ring := func(id, want string) {
		t.Helper()
		if p, _ := a.planets.get(id); p.shown()["ring"] != want {
			t.Errorf("%s has %v, want %q", id, p.shown()["ring"], want)
		}
	}
	ring("terra-nova", "black")
	ring("venus", "")
	ring("mars", "")
	ring("jupitoria", "gold")
	if p := (Planet{ID: "terra-nova", Look: Look{Pic: "x.png"}}); p.shown()["ring"] != "" {
		t.Error("a ring round a picture of somebody's own")
	}
	for _, c := range []string{"", "red", ""} {
		if code, _ := post(t, a, "ring?id=terra-nova&color="+c, nil); code != 200 {
			t.Fatal(code)
		}
		ring("terra-nova", c)
	}
	if code, _ := post(t, a, "own-picture?id=terra-nova", nil); code != 200 {
		t.Fatal(code)
	}
	ring("terra-nova", "black")
}

// Every app that had another name is found by both.
func TestNamesBefore(t *testing.T) {
	for id, names := range formerly {
		for _, name := range names {
			if k := kindOf(id); k == nil || k.name == name || !k.window(edgeClass, name) || !k.window(edgeClass, k.name) {
				t.Error(id, name)
			}
		}
	}
}

// Mars goes just outside the Earth, inside the belt of Pallas, whichever of the two comes first.
func TestMarsJoins(t *testing.T) {
	for _, order := range [][]string{{"pallas", "mars"}, {"mars", "pallas"}} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[{"id":"mercury"},{"id":"earth"},{"id":"luna","at":"earth"},{"id":"planet-x"}]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		for _, id := range order {
			if err := s.joins(id, "X:/P/"+id+".exe"); err != nil {
				t.Fatal(err)
			}
		}
		var ring []string
		for _, p := range openPlanets(d).all() {
			if p.At == "" {
				ring = append(ring, p.ID)
			}
		}
		if got := strings.Join(ring, " "); got != "mercury earth mars pallas planet-x" {
			t.Errorf("%v: %s", order, got)
		}
		s.remove("mars")
		if s.joins("mars", "X:/P/mars.exe"); find(s.all(), "mars") >= 0 {
			t.Error("it came back")
		}
	}
}

// Venus goes between Mercury and the Earth, whatever joined before; without an Earth on a ring it's the outermost.
func TestVenusJoins(t *testing.T) {
	for in, want := range map[string]string{
		`{"id":"mercury"},{"id":"earth"},{"id":"luna","at":"earth"},{"id":"mars"},{"id":"pallas"},{"id":"planet-x"}`: "mercury venus earth mars pallas planet-x",
		`{"id":"earth"},{"id":"planet-x"}`:                                                  "venus earth planet-x",
		`{"id":"mercury"},{"id":"q","name":"Venus","path":"X:/P/Venus.exe"},{"id":"earth"}`: "mercury venus earth",
		`{"id":"mercury"},{"id":"earth"},{"id":"q","path":"x:/p/venus.exe"}`:                "mercury earth venus",
	} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[`+in+`]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		if err := s.joins("venus", "X:/P/Venus.exe"); err != nil {
			t.Fatal(err)
		}
		var ring []string
		for _, p := range openPlanets(d).all() {
			if p.At == "" {
				ring = append(ring, p.ID)
			}
		}
		if got := strings.Join(ring, " "); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
		s.remove("venus")
		if s.joins("venus", "X:/P/Venus.exe"); find(s.all(), "venus") >= 0 {
			t.Error("it came back")
		}
	}
}

// Terra Nova takes the Earth's place, and Luna goes round it again, also in a system whose rings seemed full before.
func TestTerraNovaJoins(t *testing.T) {
	for in, want := range map[string]string{
		`{"id":"mercury"},{"id":"venus"},{"id":"earth"},{"id":"mars"},{"id":"luna","at":"earth"},{"id":"planet-x"}`:                                                                                                                "mercury venus terra-nova mars planet-x",
		`{"id":"mercury"},{"id":"venus"},{"id":"earth"},{"id":"mars"},{"id":"pallas"},{"id":"luna","at":"earth"},{"id":"jupitoria"},{"id":"a","path":"X:/a.exe"},{"id":"b","path":"X:/b.exe"},{"id":"plutonia"},{"id":"planet-x"}`: "mercury venus terra-nova mars pallas jupitoria a b plutonia planet-x",
		`{"id":"mercury"},{"id":"earth"},{"id":"luna","at":"earth"},{"id":"q","name":"Board","path":"x:/p/terranovaboard.exe"}`:                                                                                                    "mercury terra-nova",
	} {
		d := t.TempDir()
		os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[`+in+`]}],"now":"m"}`), 0o600)
		s := openPlanets(d)
		if err := s.joins("terra-nova", "X:/P/TerraNovaBoard.exe"); err != nil {
			t.Fatal(err)
		}
		var ring []string
		all := openPlanets(d).all()
		for _, p := range all {
			if p.At == "" && p.ID != earth {
				ring = append(ring, p.ID)
			}
		}
		if got := strings.Join(ring, " "); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
		if l := all[find(all, "luna")]; l.At != "terra-nova" {
			t.Error("Luna goes round", l.At)
		}
	}
}

// A step always goes past a planet that can be seen, never only past the fire.
func TestStepPastTheFire(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"m","name":"Mine","planets":[{"id":"mercury"},{"id":"earth"},{"id":"mars"}]}],"now":"m"}`), 0o600)
	s := openPlanets(d)
	if err := s.step("mars", -1); err != nil {
		t.Fatal(err)
	}
	if l := s.all(); find(l, "mars") > find(l, "mercury") {
		t.Error(l)
	}
}

func TestFireColors(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "settings.json"), []byte(`{"noChecks":true,"timer":true}`), 0o600) // from 1.14.1
	c := openChoices(d)
	if c.fire() != (Fire{Strength: usualFire}) || !c.timer() || c.looks() {
		t.Error(c.fire())
	}
	c.setFire(Fire{"#112233", "#aabbcc", "#ff00ff", 400})
	if f := openChoices(d).fire(); f != (Fire{"#112233", "#aabbcc", "#ff00ff", 100}) || !openChoices(d).timer() {
		t.Error(f)
	}
	c.setFire(Fire{"red;}", "#aabbcc", "#ff00ff", 0}) // not a color
	if f := openChoices(d).fire(); f != (Fire{}) {
		t.Error(f)
	}
}
