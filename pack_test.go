package main

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestPack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses the stand-ins")
	}
	d, dir, apps := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("TERRANOVA_TEST", apps)
	put(t, filepath.Join(d, "last-version"), "1.6.0", 0)
	os.WriteFile(filepath.Join(d, "planets.json"), []byte(`{"systems":[{"id":"work","name":"Work","planets":[{"id":"earth"},{"id":"x","name":"X","path":"/x"}]},{"id":"mine","name":"Mine","planets":[{"id":"sol-light","at":"sun"},{"id":"mercury","name":"Shell","ring":"red"},{"id":"earth"},{"id":"luna","at":"earth"}]}],"now":"work"}`), 0o600)
	os.WriteFile(filepath.Join(dir, "a.png"), square(200), 0o600)
	pack := func(id string) {
		os.WriteFile(filepath.Join(dir, "planets.json"), []byte(`{"id":"`+id+`","name":"More","planets":[{"id":"comet","name":"Comet","app":"Comet","site":"https://comet.example/x","picture":"a.png"},{"id":"dust","name":"Dust","app":"Dust","round":"comet","picture":"a.png"}]}`), 0o600)
	}
	a := newApp(d, "")
	before := a.planets.everything()
	pack("one")
	if err := a.planets.addPack(dir); err != nil {
		t.Fatal(err)
	}
	now := a.planets.everything()
	if now.Now != "work" || !reflect.DeepEqual(before.Systems[0], now.Systems[0]) || !reflect.DeepEqual(before.Systems[1].Planets, now.Systems[1].Planets[:4]) {
		t.Errorf("%+v", now)
	}
	l := now.Systems[1].Planets
	if len(l) != 6 || l[4].Name != "Comet" || l[4].At != "" || l[5].At != "comet" || !l[4].Fill || l[4].Ring != "" {
		t.Fatalf("%+v", l)
	}
	post(t, a, "system-go?id=mine", nil)
	shown := func(id string) map[string]any {
		list, _ := a.planetState()
		for _, m := range list {
			if m["id"] == id {
				return m
			}
		}
		return nil
	}
	if m := shown("comet"); m["found"] != true || m["path"] != "https://comet.example/x" {
		t.Error(m)
	}
	if m := shown("dust"); m["found"] != false || m["placeholder"] != nil {
		t.Error(m)
	}
	if _, j := post(t, a, "open?id=dust", nil); j["missing"] != true {
		t.Error(j)
	}
	// the app turns up
	put(t, filepath.Join(apps, "Comet.exe"), "Comet", 0)
	put(t, filepath.Join(apps, "x", "Dust.exe"), "Something else", 0)
	a.look()
	if m := shown("comet"); m["path"] != filepath.Join(apps, "Comet.exe") {
		t.Error(m)
	}
	if m := shown("dust"); m["found"] != false {
		t.Error("took another program for it")
	}
	// only once, even after one was removed
	post(t, a, "remove?id=comet", nil)
	a = newApp(d, "")
	a.planets.addPack(dir)
	if l := a.planets.all(); len(l) != 5 || find(l, "comet") >= 0 {
		t.Errorf("%+v", l)
	}
	// placeholders that nobody filled make way for our own four, and only then
	for _, filled := range []bool{false, true} {
		os.WriteFile(filepath.Join(dir, "planets.json"), []byte(`{"id":"two","name":"More","ours":true,"planets":[{"id":"comet","name":"Comet","app":"Comet","picture":"a.png"}]}`), 0o600)
		a := newApp(t.TempDir(), "")
		if filled {
			a.planets.change(func(l []Planet) ([]Planet, error) { l[1].Path = "/x"; return l, nil })
		}
		if err := a.planets.addPack(dir); err != nil {
			t.Fatal(err)
		}
		l := a.planets.all()
		if got := find(l, "sol-light") >= 0; got == filled || find(l, "comet") < 0 || filled != (len(l) == 7) {
			t.Errorf("%v %+v", filled, l)
		}
	}
	os.WriteFile(filepath.Join(dir, "planets.json"), []byte(`{"id":"bad","planets":[{"id":"earth","name":"E","site":"x.com","picture":"a.png"}]}`), 0o600)
	if a.planets.addPack(dir) == nil {
		t.Error("changed the Earth")
	}
}
