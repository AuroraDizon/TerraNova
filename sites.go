package main

// Planets that open a website: its address, its name and its icon.

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"html"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

var errSite = errors.New("That isn't a website's address. It looks like example.com.")

// isSite says whether a planet opens a website. Only siteOf makes such a path.
func isSite(path string) bool {
	return strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://")
}

// siteOf makes a whole address of what was typed. Only web pages will do: it's handed to Windows.
func siteOf(typed string) (string, error) {
	s := strings.TrimSpace(typed)
	if len(s) > 2000 {
		return "", errors.New("That address is too long.")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
		if u, err := url.Parse(s); err == nil && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()) != nil) {
			s = "http" + strings.TrimPrefix(s, "https") // something at home
		}
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.User != nil || !siteHost(u.Hostname()) {
		return "", errSite
	}
	u.Host = strings.ToLower(u.Host)
	var b strings.Builder
	for _, c := range []byte(u.String()) {
		if c <= ' ' || c >= 0x7f || strings.IndexByte("\"<>\\^`{|}", c) >= 0 {
			const hex = "0123456789ABCDEF"
			b.Write([]byte{'%', hex[c>>4], hex[c&15]})
		} else {
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}

func siteHost(h string) bool {
	if h == "localhost" || net.ParseIP(h) != nil {
		return true
	}
	return strings.Contains(strings.Trim(h, "."), ".") && !strings.Contains(h, "..") && !strings.ContainsFunc(h, func(r rune) bool {
		return r != '.' && r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	})
}

// siteName is a name for a site whose page doesn't give one: "Example" for www.example.com.
func siteName(path string) string {
	u, err := url.Parse(path)
	if err != nil {
		return "Website"
	}
	h := strings.TrimPrefix(u.Hostname(), "www.")
	if net.ParseIP(h) != nil {
		return h
	}
	h, _, _ = strings.Cut(h, ".")
	r := []rune(h)
	if len(r) == 0 {
		return "Website"
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

var (
	tagLink  = regexp.MustCompile(`(?is)<(link|meta)\b[^>]*>`)
	tagParts = regexp.MustCompile(`(?is)\b(rel|href|property|name|content)\s*=\s*("[^"]*"|'[^']*'|[^\s"'>]+)`)
)

// pageSays finds a page's own name and where its icons are.
func pageSays(page string) (name string, icons []string) {
	for _, tag := range tagLink.FindAllString(page, 400) {
		has := map[string]string{}
		for _, m := range tagParts.FindAllStringSubmatch(tag, 12) {
			has[strings.ToLower(m[1])] = strings.TrimSpace(html.UnescapeString(strings.Trim(m[2], `"'`)))
		}
		if strings.EqualFold(has["property"], "og:site_name") && name == "" {
			name = strings.Join(strings.Fields(has["content"]), " ")
		}
		rel := strings.Fields(strings.ToLower(has["rel"]))
		if has["href"] == "" || len(icons) >= 12 {
			continue
		}
		if slices.ContainsFunc(rel, func(s string) bool { return strings.HasPrefix(s, "apple-touch-icon") }) {
			icons = append([]string{has["href"]}, icons...) // these are the large ones
		} else if slices.Contains(rel, "icon") {
			icons = append(icons, has["href"])
		}
	}
	return
}

const smallestIcon = 48 // anything smaller is a smudge at a planet's size

// visit asks a website for its name and icon. Either may be missing. Nothing but the request is sent.
func visit(path string) (name string, icon image.Image) {
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	defer stop()
	home, err := url.Parse(path)
	if err != nil {
		return
	}
	if b, at, err := getPage(ctx, path, 1<<20, true); err == nil {
		home = at
		var icons []string
		name, icons = pageSays(string(b))
		icon = bestIcon(ctx, home, icons)
	}
	if icon == nil {
		icon = bestIcon(ctx, home, []string{"/apple-touch-icon.png", "/favicon.ico"})
	}
	return
}

func bestIcon(ctx context.Context, home *url.URL, from []string) (best image.Image) {
	for _, s := range from {
		at, err := home.Parse(s)
		if err != nil || at.Scheme != "http" && at.Scheme != "https" {
			continue
		}
		b, _, err := getPage(ctx, at.String(), 2<<20, false)
		if err != nil {
			continue
		}
		m := readIcon(b)
		if m == nil || min(m.Bounds().Dx(), m.Bounds().Dy()) < smallestIcon {
			continue
		}
		if best == nil || m.Bounds().Dx() > best.Bounds().Dx() {
			best = m
		}
		if best.Bounds().Dx() >= 120 {
			return
		}
	}
	return
}

// getPage gets at most this much; the start of a long page will do, half an icon won't.
func getPage(ctx context.Context, from string, most int64, part bool) ([]byte, *url.URL, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", from, nil)
	if err != nil {
		return nil, nil, err
	}
	r.Header.Set("User-Agent", "Mozilla/5.0 (compatible; TerraNova)")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, most+1))
	if err == nil && (res.StatusCode != 200 || int64(len(b)) > most && !part) {
		err = errors.New(res.Status)
	}
	return b, res.Request.URL, err
}

func readIcon(b []byte) image.Image {
	if m := readICO(b); m != nil {
		return m
	}
	if c, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width > 1024 || c.Height > 1024 {
		return nil
	}
	m, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return m
}

// readICO takes the largest picture out of an .ico: a PNG, or a bitmap with 32 bits.
func readICO(b []byte) (best image.Image) {
	le := binary.LittleEndian
	if len(b) < 6 || le.Uint32(b) != 0x10000 {
		return nil
	}
	for i := range min(int(le.Uint16(b[4:])), 64) {
		if len(b) < 22+16*i {
			break
		}
		e := b[6+16*i:]
		n, at := uint64(le.Uint32(e[8:])), uint64(le.Uint32(e[12:]))
		if at+n > uint64(len(b)) || n < 40 {
			continue
		}
		var m image.Image
		if d := b[at : at+n]; bytes.HasPrefix(d, []byte("\x89PNG")) {
			if c, err := png.DecodeConfig(bytes.NewReader(d)); err == nil && c.Width <= 1024 && c.Height <= 1024 {
				if x, err := png.Decode(bytes.NewReader(d)); err == nil {
					m = x
				}
			}
		} else if w, h := int(le.Uint32(d[4:])), int(le.Uint32(d[8:]))/2; le.Uint32(d) == 40 && le.Uint16(d[14:]) == 32 && w > 0 && w <= 256 && h > 0 && h <= 256 && len(d) >= 40+w*h*4 {
			x := image.NewNRGBA(image.Rect(0, 0, w, h))
			for j := range w * h { // the bottom row comes first, blue before red
				q, o := d[40+j*4:], x.PixOffset(j%w, h-1-j/w)
				x.Pix[o], x.Pix[o+1], x.Pix[o+2], x.Pix[o+3] = q[2], q[1], q[0], q[3]
			}
			m = x
		}
		if m != nil && (best == nil || m.Bounds().Dx() > best.Bounds().Dx()) {
			best = m
		}
	}
	return
}

// planetsToSpare are for a website without an icon that can be used.
var planetsToSpare = []string{"sol-mars", "ice-blue", "gas-violet", "rocky-ocean", "gas-amber", "sol-neptune", "rocky-violet", "gas-green", "moon-sulfur", "sol-venus", "rocky-jungle", "ice-cracked", "gas-rose", "rocky-lava", "sol-uranus", "moon-rust"}

// anotherPlanet gives one that isn't in this system yet.
func anotherPlanet(l []Planet) string {
	for _, s := range planetsToSpare {
		if !slices.ContainsFunc(l, func(p Planet) bool { return p.Icon == s }) {
			return s
		}
	}
	return planetsToSpare[len(l)%len(planetsToSpare)]
}

// faceOf gives what's shown for a program or website: its name, if it has its own, and its icon.
func faceOf(path string) (string, image.Image) {
	if isSite(path) {
		return visit(path)
	}
	return "", iconOf(path)
}
