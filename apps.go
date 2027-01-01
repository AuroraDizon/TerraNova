package main

// Our own eleven apps, where they are on this PC, and finding them.

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type kind struct {
	id, name, about string
	file            *regexp.Regexp // the program's file name, also when Windows added "(1)" to it
	window          func(class, title string) bool
	page            string   // in the program when it doesn't say its name (an early Luna doesn't)
	old             []string // versions that a different program with the same name replaced: only opened if it's the only one
}

func exeName(n string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)^` + n + `( ?\(\d+\)| - copy( \(\d+\))?)?\.exe$`)
}

// titled matches an app's main window: its name, perhaps with a count of unread messages in front.
func titled(name string) func(class, title string) bool {
	re := regexp.MustCompile(`^(\(\d+\) )?` + name + `$`)
	return func(class, title string) bool { return class == edgeClass && re.MatchString(title) }
}

// withServer matches the main window of Mercury or Jupitoria, which may have a server's name in front, but not its
// popped-out halves.
func withServer(name string) func(class, title string) bool {
	return func(class, title string) bool {
		return class == edgeClass && (title == name || strings.HasSuffix(title, " · "+name) &&
			!strings.HasPrefix(title, "Terminal · ") && !strings.HasPrefix(title, "Files · "))
	}
}

// Edge and Chrome windows, which Sol Light, Mercury, Planet X, Europa, Pallas, Jupitoria, Plutonia, Neptuna, Tempest, Mars, Venus and Solarium itself are drawn in.
const edgeClass = "Chrome_WidgetWin_1"

// Solarium's own windows, by page. Their titles are how it finds them again.
var pages = map[string]string{"main": "Solarium", "timer": "Timer · Solarium", "charts": "Charts · Solarium",
	"ideas": "Ideas · Solarium", "hansei": "Hansei · Solarium"}

// pageOf says which of Solarium's windows this is, or "".
func pageOf(class, title string) string {
	for id, t := range pages {
		if class == edgeClass && title == t {
			return id
		}
	}
	return ""
}

func isOurs(class, title string) bool { return pageOf(class, title) != "" }
func isPage(id string) func(class, title string) bool {
	return func(class, title string) bool { return pageOf(class, title) == id }
}

var kinds = []kind{
	{"sol-light", "Sol Light", "Private group chat, films, music and books", exeName("SolLight"), titled("Sol Light"), "", nil},
	{"mercury", "Mercury", "SSH terminal and file system manager", exeName("Mercury"), withServer("Mercury"), "", nil},
	{"luna", "Luna", "Desktop clock with your news feeds", exeName("Luna"), func(class, title string) bool {
		return class == "LunaClock" || class == edgeClass && title == "Luna"
	}, "<title>Luna</title>", []string{"1.0.0", "1.1.0"}},
	{"planet-x", "Planet X", "Game table for Dungeons & Dragons", exeName("PlanetX"), titled("Planet X"), "", nil},
	{"europa", "Europa", "Music player and server for your own music", exeName("Europa"), titled("Europa"), "", nil},
	{"pallas", "Pallas", "Dictation: writes down what you say", exeName("Pallas"), titled("Pallas"), "", nil},
	{"jupitoria", "Jupitoria", "Converts, renames and tidies your files", exeName("Jupitoria"), withServer("Jupitoria"), "", nil},
	{"plutonia", "Plutonia Archive", "Series bibles, PDFs and ebooks", exeName("Plutonia"), titled("Plutonia( Archive)?"), "", nil}, // just Plutonia until its 0.4.1
	{"neptune", "Neptuna", "A calm place to write a novel", exeName("Neptune"), titled("Neptun(a|ia|e)"), "", nil},
	{"tempest", "Tempest", "PDF notebook for your pen", exeName("Tempest"), titled("Tempest"), "", nil},
	// its window and program have longer names, so that nothing takes it for Solarium, which was called Terra Nova until 1.14.1
	{"terra-nova", "Terra Nova", "To-do board, focus timer and statistics", exeName("TerraNovaBoard"), titled("Terra Nova · Board"), "", nil},
	{"mars", "Mars", "Maps of lands, seas and stars", exeName("Mars"), titled("Mars"), "", nil},
	{"venus", "Venus", "Reads aloud whatever you highlight", exeName("Venus"), titled("Venus"), "", nil},
}

// formerly are the names that apps had: older copies still say them.
var formerly = map[string][]string{"plutonia": {"Plutonia"}, "neptune": {"Neptune", "Neptunia"}} // until 0.4.1, and 1.7.0 and 1.8.2

func kindOf(id string) *kind {
	for i := range kinds {
		if kinds[i].id == id {
			return &kinds[i]
		}
	}
	return nil
}

type place struct {
	Path   string `json:"path"`
	Picked bool   `json:"picked"` // chosen by hand, so Solarium never swaps it for another copy
}

// Store remembers the places in %AppData%\TerraNova\terranova.json.
type Store struct {
	mu   sync.Mutex
	file string
	apps map[string]place
}

func openStore(dir string) *Store {
	s := &Store{file: filepath.Join(dir, "terranova.json"), apps: map[string]place{}}
	if b, err := os.ReadFile(s.file); err == nil {
		// a damaged file only costs another look around
		if json.Unmarshal(b, &s.apps) != nil || s.apps == nil {
			s.apps = map[string]place{}
		}
	}
	return s
}

func (s *Store) get(id string) place {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.apps[id]
}

func (s *Store) set(id string, p place) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.apps[id] == p {
		return nil
	}
	s.apps[id] = p
	b, err := json.MarshalIndent(s.apps, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.file)
}

func isFile(p string) bool {
	i, err := os.Stat(p)
	return p != "" && err == nil && i.Mode().IsRegular()
}

type root struct {
	dir   string
	depth int
}

// folders that never hold these apps and can be very big
var skip = regexp.MustCompile(`(?i)^(\..*|\$.*|windows\.old|programdata|users|program files.*|appdata|node_modules|site-packages|system volume information|recovery)$`)

// skipped also leaves out Windows' own folder, but not one called "Windows" in a download, which is where Europa's program is.
func skipped(path string) bool {
	name, up := filepath.Base(path), filepath.Dir(path)
	return skip.MatchString(name) || strings.EqualFold(name, "windows") && filepath.Dir(up) == up
}

// is says whether a program is this app, and whether it's one of the replaced versions.
func (k *kind) is(path string) (yes, old bool) {
	name, version := about(path)
	if name == "" && k.page != "" {
		b, err := os.ReadFile(path)
		return err == nil && bytes.Contains(b, []byte(k.page)), false
	}
	return name == k.name || slices.Contains(formerly[k.id], name), slices.Contains(k.old, version)
}

// search goes through the likely folders, a few levels deep, and gives every copy of the apps it
// meets. extra are single files worth checking, such as programs Windows remembers being opened.
func search(kinds []kind, roots []root, extra []string, until time.Time) map[string][]string {
	found, older, seen := map[string][]string{}, map[string][]string{}, map[string]bool{}
	check := func(path string) {
		name := filepath.Base(path)
		for _, k := range kinds {
			if key := strings.ToLower(path); k.file.MatchString(name) && !seen[key] {
				seen[key] = true
				if !isFile(path) {
					continue
				}
				if yes, old := k.is(path); old && yes {
					older[k.id] = append(older[k.id], path)
				} else if yes {
					found[k.id] = append(found[k.id], path)
				}
			}
		}
	}
	for _, p := range extra {
		check(p)
	}
	for _, r := range roots {
		filepath.WalkDir(r.dir, func(path string, d fs.DirEntry, err error) error {
			if time.Now().After(until) {
				return fs.SkipAll
			}
			if err != nil {
				if d != nil && d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if !d.IsDir() {
				check(path)
				return nil
			}
			if path == r.dir {
				return nil
			}
			rel, _ := filepath.Rel(r.dir, path)
			if skipped(path) || strings.Count(rel, string(filepath.Separator)) >= r.depth {
				return fs.SkipDir
			}
			return nil
		})
	}
	for id, paths := range older {
		if len(found[id]) == 0 {
			found[id] = paths
		}
	}
	return found
}

// newest is the copy with the latest date: after an update, that's the one to open.
func newest(paths []string) string {
	best, at := "", time.Time{}
	for _, p := range paths {
		if i, err := os.Stat(p); err == nil && (best == "" || i.ModTime().After(at)) {
			best, at = p, i.ModTime()
		}
	}
	return best
}
