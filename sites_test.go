package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSiteOf(t *testing.T) {
	for in, want := range map[string]string{
		"example.com": "https://example.com", " https://www.Example.com/A b?q=\"x\" ": "https://www.example.com/A%20b?q=%22x%22",
		"http://moon.example/x#y": "http://moon.example/x#y", "192.168.1.20:8096/web": "http://192.168.1.20:8096/web", "localhost:3000": "http://localhost:3000",
		"example.com:8443/a?b=c&d=%20": "https://example.com:8443/a?b=c&d=%20",
	} {
		if got, err := siteOf(in); got != want || err != nil {
			t.Error(in, got, err)
		}
	}
	for _, in := range []string{"", "notes", "javascript:alert(1)", "file:///C:/x.exe", "ftp://example.com", `C:\Games\a.exe`, "https://", "https://a b.com", "https://me:secret@example.com", "shell:AppsFolder", "http://\"x\".com", "a..com", "https://exam\nple.com", "https://-", strings.Repeat("a", 2001) + ".com"} {
		if got, err := siteOf(in); err == nil {
			t.Error(in, "became", got)
		}
	}
	if siteName("https://www.starmap.example/x") != "Starmap" || siteName("http://10.0.0.2:80") != "10.0.0.2" {
		t.Error(siteName("https://www.starmap.example/x"))
	}
}

func square(n int) []byte {
	m := image.NewNRGBA(image.Rect(0, 0, n, n))
	for i := range m.Pix {
		m.Pix[i] = 200
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

// ico makes one that holds a 64-pixel bitmap whose first (bottom) row is blue.
func ico() []byte {
	n := 64
	d := make([]byte, 40+n*n*4)
	binary.LittleEndian.PutUint32(d, 40)
	binary.LittleEndian.PutUint32(d[4:], uint32(n))
	binary.LittleEndian.PutUint32(d[8:], uint32(2*n))
	binary.LittleEndian.PutUint16(d[14:], 32)
	for i := range n * n {
		d[40+4*i+3] = 255
		if i < n {
			d[40+4*i] = 255
		}
	}
	h := make([]byte, 22)
	h[2], h[4] = 1, 1
	binary.LittleEndian.PutUint32(h[14:], uint32(len(d)))
	binary.LittleEndian.PutUint32(h[18:], 22)
	return append(h, d...)
}

func TestSites(t *testing.T) {
	icon := readICO(ico())
	if icon == nil || icon.Bounds().Dx() != 64 {
		t.Fatal("ico")
	}
	if _, _, b, _ := icon.At(0, 63).RGBA(); b != 0xffff {
		t.Error("upside down")
	}
	for i := range ico() { // cut short anywhere, it mustn't stop the program
		readIcon(ico()[:i])
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Write([]byte(`<head><meta content="Star &amp; Moon" property="og:site_name"><link rel=icon href=/small.png><link href='/big.png' rel='apple-touch-icon'>`))
		case "/big.png":
			w.Write(square(180))
		case "/small.png", "/plain/favicon.ico":
			w.Write(square(16))
		case "/plain":
			w.Write([]byte("hello"))
		default:
			w.WriteHeader(404)
		}
	}))
	defer site.Close()
	a := newApp(t.TempDir(), "")
	do := func(what string, code int) map[string]any {
		t.Helper()
		c, j := post(t, a, what, nil)
		if c != code {
			t.Fatal(what, c, j)
		}
		return j
	}
	id := do("add?site="+site.URL, 200)["id"].(string)
	p, _ := a.planets.get(id)
	if p.Name != "Star & Moon" || p.Path != site.URL || p.Pic == "" || p.Ring == "" {
		t.Errorf("%+v", p)
	}
	// another address: its name goes along; no usable icon, so a planet
	do("choose?id="+id+"&site="+site.URL+"/plain", 200)
	if p, _ = a.planets.get(id); p.Name != "127.0.0.1" || p.Icon == "" || p.Path != site.URL+"/plain" {
		t.Errorf("%+v", p)
	}
	do("own-picture?id="+id, 400)
	do("open?id="+id, 200)
	// a placeholder keeps its planet
	l := a.planets.all()
	do("choose?id="+l[1].ID+"&site="+site.URL, 200)
	if p, _ = a.planets.get(l[1].ID); p.Icon != l[1].Icon || p.Name != "Star & Moon" {
		t.Errorf("%+v", p)
	}
	do("add?site=javascript:alert(1)", 400)
	do("add?site=", 400)
	do("choose?id="+l[4].ID+"&site=file:///x", 400)
}

func TestInTime(t *testing.T) {
	if _, ok := inTime(10*time.Millisecond, func() int { time.Sleep(time.Second); return 1 }); ok {
		t.Error("waited")
	}
	if v, ok := inTime(time.Second, func() int { return 2 }); !ok || v != 2 {
		t.Error(v, ok)
	}
}
