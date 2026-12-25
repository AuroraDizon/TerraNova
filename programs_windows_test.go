package main

import (
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func makeLink(t *testing.T, file, to, args, icon string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	onShell(func() {
		var sl, pf *com
		pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLink)), uintptr(unsafe.Pointer(&sl)))
		defer sl.release()
		u := func(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
		sl.call(20, uintptr(unsafe.Pointer(u(to))))
		sl.call(11, uintptr(unsafe.Pointer(u(args))))
		if icon != "" {
			sl.call(17, uintptr(unsafe.Pointer(u(icon))), 0)
		}
		sl.call(0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&pf)))
		defer pf.release()
		if !pf.call(6, uintptr(unsafe.Pointer(u(file))), 1) {
			t.Error("no shortcut made", file)
		}
	})
}

func shot(t *testing.T, name string, m image.Image) {
	if m == nil {
		t.Errorf("%s: no icon", name)
		return
	}
	l := study(m)
	t.Logf("%s: %v, cut to %v, fill %v, light %v, %s", name, m.Bounds(), l.img.Bounds(), l.fill, l.light, l.ring)
	if d := os.Getenv("TERRANOVA_ICONS"); d != "" {
		f, _ := os.Create(filepath.Join(d, name+".png"))
		png.Encode(f, l.img)
		f.Close()
	}
}

func TestProgramsOnWindows(t *testing.T) {
	win, _ := windows.GetWindowsDirectory()
	menu, _ := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	note := filepath.Join(win, "notepad.exe")
	dir := filepath.Join(menu, "Terra Nova test")
	defer os.RemoveAll(dir)
	makeLink(t, filepath.Join(dir, "Test Notes.lnk"), note, "", "")
	makeLink(t, filepath.Join(dir, "Test Ärger ☾.lnk"), note, `/x "a b"`, filepath.Join(win, "regedit.exe"))
	makeLink(t, filepath.Join(dir, "Test Manual page.lnk"), filepath.Join(win, "win.ini"), "", "")
	got := map[string]string{}
	for _, p := range tidyList(programs()) {
		got[p.name] = p.path
	}
	if got["Test Notes"] == "" || got["Test Ärger ☾"] == "" || got["Test Manual page"] != "" {
		t.Error(got)
	}
	if p, a := target(got["Test Ärger ☾"]); p != note || a != `/x "a b"` {
		t.Error(p, a)
	}
	shot(t, "exe", iconOf(note))
	shot(t, "link", iconOf(got["Test Notes"]))
	shot(t, "link with its own", iconOf(got["Test Ärger ☾"]))
	shot(t, "from the file", fileIcon(filepath.Join(win, "regedit.exe"), 0))
	if m := iconOf(filepath.Join(win, "win.ini")); m == nil {
		t.Log("a text file has no icon here")
	}
	var l []program // the way the store's apps are listed, on an ordinary folder
	onShell(func() { l = items(win) })
	if len(l) < 5 || !slices.ContainsFunc(l, func(p program) bool { return strings.EqualFold(filepath.Base(p.path), "notepad.exe") }) {
		t.Error("listed only", l)
	}
	t.Log(l[0])

	if findProgram(note) != 0 {
		t.Skip("Notepad is open already")
	}
	c := exec.Command(note)
	c.Start()
	defer c.Process.Kill()
	var h uintptr
	for i := 0; i < 50 && h == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		h = findProgram(got["Test Notes"])
	}
	if h == 0 || findProgram(got["Test Ärger ☾"]) != 0 {
		t.Error("window", h)
	}
}
