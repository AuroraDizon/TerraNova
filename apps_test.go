package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, path, product string, age time.Duration) string {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o700)
	if err := os.WriteFile(path, []byte(product), 0o600); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-age)
	os.Chtimes(path, at, at)
	return path
}

func TestLook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("would go through the whole PC")
	}
	d := t.TempDir()
	t.Setenv("TERRANOVA_TEST", d)
	put(t, filepath.Join(d, "Mercury", "Mercury.exe"), "Mercury", 48*time.Hour)
	merc := put(t, filepath.Join(d, "Mercury (1)", "Mercury", "mercury (2).exe"), "Mercury", time.Hour)
	put(t, filepath.Join(d, "Luna.exe"), "Somebody else's Luna", 0)
	luna := put(t, filepath.Join(d, "old", "Luna.exe"), "Luna", 99*time.Hour)
	put(t, filepath.Join(d, "SolLightServer.exe"), "Sol Light", 0)
	put(t, filepath.Join(d, "a", "b", "c", "d", "e", "PlanetX.exe"), "Planet X", 0) // too deep

	a := newApp(t.TempDir(), "")
	a.look()
	for id, want := range map[string]string{"mercury": merc, "luna": luna, "sol-light": "", "planet-x": ""} {
		if got := a.store.get(id).Path; got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}

	// a newer copy takes over, but not from one chosen by hand
	merc = put(t, filepath.Join(d, "new", "Mercury.exe"), "Mercury", 0)
	a.store.set("luna", place{luna, true})
	put(t, filepath.Join(d, "new", "Luna.exe"), "Luna", 0)
	a.look()
	if a.store.get("mercury").Path != merc || a.store.get("luna").Path != luna {
		t.Error(a.store.apps)
	}

	// moved: found again, also when it was chosen by hand; and remembered next time
	os.Remove(luna)
	a.look()
	if got := openStore(filepath.Dir(a.store.file)).get("luna"); got != (place{filepath.Join(d, "new", "Luna.exe"), false}) {
		t.Error(got)
	}
}

// An early Luna doesn't say its name, and is older than a different Luna 1.1 that may still be around.
func TestTwoLunas(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("would go through the whole PC")
	}
	d := t.TempDir()
	t.Setenv("TERRANOVA_TEST", d)
	a := newApp(t.TempDir(), "")
	want := func(p string) {
		t.Helper()
		if a.look(); a.store.get("luna").Path != p {
			t.Fatalf("got %q, want %q", a.store.get("luna").Path, p)
		}
	}
	want(put(t, filepath.Join(d, "a", "Luna.exe"), "Luna|1.1.0", time.Hour))
	want(put(t, filepath.Join(d, "b", "Luna.exe"), "<title>Luna</title>", 9*time.Hour))
	put(t, filepath.Join(d, "x", "Luna.exe"), "<title>Something else</title>", 0)
	want(put(t, filepath.Join(d, "c", "Luna.exe"), "Luna|2.0.0", 0))
}

// Europa's program is in a folder called Windows; Windows' own, at the top of a drive, is left out.
func TestFolderCalledWindows(t *testing.T) {
	d := t.TempDir()
	exe := put(t, filepath.Join(d, "Europa 1.1.3", "Windows", "Europa.exe"), "Europa", 0)
	k := *kindOf("europa")
	k.name, k.page = "", "Europa" // recognised by what's inside, as this is no real program
	if got := search([]kind{k}, []root{{d, 3}}, nil, time.Now().Add(time.Minute)); len(got["europa"]) != 1 || got["europa"][0] != exe {
		t.Error(got)
	}
	top := filepath.VolumeName(d) + string(filepath.Separator)
	if !skipped(filepath.Join(top, "Windows")) || skipped(filepath.Join(d, "Windows")) {
		t.Error("the wrong Windows folder")
	}
}

// Browsers remember a page's icon by its address, so each version needs its own.
func TestIconAddress(t *testing.T) {
	if b, _ := webFS.ReadFile("web/index.html"); !strings.Contains(string(b), `href="icon-256.png?`+appVersion+`"`) {
		t.Error("put the version behind icon-256.png in web/index.html")
	}
}

func TestWindows(t *testing.T) {
	for _, c := range []struct {
		id, class, title string
		want             bool
	}{
		{"sol-light", edgeClass, "(3) Sol Light", true},
		{"sol-light", edgeClass, "Forum · Sol Light", false},
		{"sol-light", edgeClass, "Sol Light - Google Chrome", false},
		{"mercury", edgeClass, "my server · Mercury", true},
		{"mercury", edgeClass, "Files · my server · Mercury", false},
		{"luna", "LunaClock", "Luna", true},
		{"luna", edgeClass, "Luna", true},
		{"luna", edgeClass, "Luna - Google Chrome", false},
		{"jupitoria", edgeClass, "Jupitoria", true},
		{"jupitoria", edgeClass, "my server · Jupitoria", true},
		{"jupitoria", edgeClass, "Terminal · my server · Jupitoria", false},
		{"plutonia", edgeClass, "Plutonia", true},
		{"plutonia", edgeClass, "Plutonia Archive", true},
		{"plutonia", edgeClass, "Plutonia Archives", false},
		{"neptune", edgeClass, "Neptuna", true},
		{"neptune", edgeClass, "Neptune", true},
		{"neptune", edgeClass, "Neptunia", true},
		{"neptune", edgeClass, "Neptunes", false},
		{"tempest", edgeClass, "Tempest", true},
		{"mars", edgeClass, "Mars", true},
		{"venus", edgeClass, "Venus", true},
		{"venus", "VenusFloating", "Venus player", false},
		{"planet-x", edgeClass, "Planet X", true},
		{"europa", edgeClass, "Europa", true},
		{"europa", "EuropaPopout", "Europa, small player", false},
	} {
		if got := kindOf(c.id).window(c.class, c.title); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
