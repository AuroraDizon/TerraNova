package main

// Ready-made planets to add: a folder called "Planets to add" beside the program, with planets.json and
// their pictures. Each pack goes in once, so a planet that's removed afterwards stays away.

import (
	"encoding/json"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const packFolder = "Planets to add"

type pack struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Ours    bool         `json:"ours"` // our own four come back where 1.5.0 and 1.6.0 put placeholders instead
	Planets []packPlanet `json:"planets"`
}

type packPlanet struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Round   string `json:"round"`   // the planet of the pack it's a moon of
	App     string `json:"app"`     // the program to look for, see Planet.App
	Site    string `json:"site"`    // what it opens until that's found
	Picture string `json:"picture"` // a png in the same folder, which fills the whole disc
}

var (
	packID  = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	appName = regexp.MustCompile(`^[\p{L}\p{N}]+( [\p{L}\p{N}]+)*$`)
)

// lookedFor is the app a planet waits for, found the way our own four are.
func (p Planet) lookedFor() *kind {
	if p.App == "" || kindOf(p.ID) != nil {
		return nil
	}
	return &kind{id: strings.ReplaceAll(strings.ToLower(p.App), " ", "-"), name: p.App, file: exeName(regexp.QuoteMeta(strings.ReplaceAll(p.App, " ", ""))),
		window: func(class, title string) bool {
			return class == edgeClass && (title == p.App || strings.HasSuffix(title, " · "+p.App))
		}}
}

// allKinds gives our own apps, and those that planets in any system wait for.
func (a *App) allKinds() []kind {
	l := slices.Clone(kinds)
	for _, x := range a.planets.everything().Systems {
		for _, p := range x.Planets {
			if k := p.lookedFor(); k != nil && !slices.ContainsFunc(l, func(o kind) bool { return o.id == k.id }) {
				l = append(l, *k)
			}
		}
	}
	return l
}

// addPack puts the folder's planets in the system that has most of our own apps. Nothing in it changes but
// that; without room there, they get a system of their own.
func (s *Planets) addPack(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "planets.json"))
	if err != nil {
		return nil // there's no pack
	}
	var k pack
	if err := json.Unmarshal(b, &k); err != nil {
		return err
	}
	if !packID.MatchString(k.ID) {
		return errors.New("the pack has no name")
	}
	if slices.Contains(s.everything().Packs, k.ID) {
		return nil
	}
	var l []Planet
	for _, q := range k.Planets {
		p := Planet{ID: q.ID, Name: short(q.Name), At: q.Round, App: q.App}
		if !packID.MatchString(q.ID) || q.ID == earth || q.ID == inMiddle || kindOf(q.ID) != nil || p.Name == "" || q.App != "" && !appName.MatchString(q.App) || q.App == "" && q.Site == "" {
			return errors.New("the pack has a planet that isn't right: " + q.ID)
		}
		if q.Site != "" {
			if p.Path, err = siteOf(q.Site); err != nil {
				return err
			}
		}
		f, err := os.Open(filepath.Join(dir, filepath.Base(q.Picture)))
		if err != nil {
			return err
		}
		m, err := png.Decode(f)
		f.Close()
		if err != nil {
			return err
		}
		if err := s.dress(&p.Look, p.ID, m); err != nil {
			return err
		}
		p.Ring, p.Fill, p.Light, p.Own = "", true, false, true // it's a whole logo
		l = append(l, p)
	}
	l = settle(l)
	err = s.changeAll(func(u *universe) error {
		best, most := 0, -1
		for i, x := range u.Systems {
			n := 0
			for _, p := range x.Planets {
				if kindOf(p.ID) != nil {
					n++
				}
			}
			if n > most {
				best, most = i, n
			}
		}
		x := &u.Systems[best]
		if k.Ours && most == 0 {
			for i := range u.Systems {
				if !slices.ContainsFunc(u.Systems[i].Planets, func(p Planet) bool { return p.ID != earth && !p.placeholder() }) && len(u.Systems[i].Planets) > 1 {
					x = &u.Systems[i]
					x.Planets, u.Welcome = firstFour(), false
					break
				}
			}
		}
		left := slices.DeleteFunc(slices.Clone(l), func(p Planet) bool { return find(x.Planets, p.ID) >= 0 })
		if count(x.Planets, "")+count(left, "") <= maxOnRing {
			x.Planets = append(x.Planets, left...)
		} else if len(u.Systems) < maxSystems {
			u.Systems = append(u.Systems, System{ID: newID(5), Name: short(k.Name), Planets: append([]Planet{{ID: earth}}, l...)})
		} else {
			return errors.New("there is no room for them")
		}
		u.Packs = append(u.Packs, k.ID)
		return nil
	})
	if err != nil {
		for _, p := range l {
			os.Remove(s.picture(p.Pic))
		}
	}
	return err
}
