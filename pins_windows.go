package main

// The taskbar button. Windows draws a pinned button with the picture its shortcut names, whatever icon
// the window has. That shortcut keeps pointing at the program it was made with, so with every version in
// a folder of its own it shows an old icon, or a blank page once the old folder is gone.

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed solarium.ico
var logo []byte

const taskbarID = "TerraNova.Desktop"

// logoFile keeps the logo in a place that stays when the program's folder is replaced. Its name changes
// with the picture, so that Windows can't show an older one it remembers.
func logoFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(logo)
	p := filepath.Join(dir, "TerraNova", "logo-"+hex.EncodeToString(sum[:4])+".ico")
	if i, err := os.Stat(p); err == nil && i.Size() == int64(len(logo)) {
		return p
	}
	if os.MkdirAll(filepath.Dir(p), 0o700) != nil || swapIn(p, logo) != nil {
		return ""
	}
	return p
}

// iconPlace is what windows and shortcuts name as their icon.
func iconPlace(exe string) string {
	if p := logoFile(); p != "" {
		return p
	}
	return exe
}

var ownProgram = regexp.MustCompile(`(?i)^(solarium|terra ?nova|orrery)( ?\(\d+\)| - copy( \(\d+\))?)?\.exe$`) // its earlier names; the Terra Nova made later is TerraNovaBoard.exe

// fixPins makes Solarium's own shortcuts on the taskbar, in the Start menu and on the desktop open this
// copy and show its logo. One that opens a newer version is left alone.
func fixPins(exe string) {
	var dirs []string
	if d, err := windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0); err == nil {
		q := filepath.Join(d, `Microsoft\Internet Explorer\Quick Launch`)
		dirs = append(dirs, filepath.Join(q, `User Pinned\TaskBar`), filepath.Join(q, `User Pinned\StartMenu`))
		more, _ := filepath.Glob(filepath.Join(q, `User Pinned\ImplicitAppShortcuts\*`))
		dirs = append(dirs, more...)
	}
	for _, f := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Programs, windows.FOLDERID_Desktop} {
		if d, err := windows.KnownFolderPath(f, 0); err == nil {
			dirs = append(dirs, d)
		}
	}
	icon, changed := iconPlace(exe), false
	onShell(func() {
		for _, d := range dirs {
			files, _ := filepath.Glob(filepath.Join(d, "*.lnk"))
			for _, f := range files {
				l, ok := readLink(f)
				if !ok || !ownProgram.MatchString(filepath.Base(l.path)) || l.args != "" {
					continue
				}
				if strings.EqualFold(l.path, exe) && strings.EqualFold(l.icon, icon) && l.index == 0 {
					continue
				}
				if name, v := about(l.path); name == "Solarium" && newer(v, appVersion) {
					continue
				}
				if pointLink(f, exe, icon) {
					changed = true
					notifyFile(f)
				}
			}
		}
	})
	if changed {
		pChangeNotify.Call(0x08000000, 0, 0, 0)
	}
}

func notifyFile(path string) {
	if p, err := windows.UTF16PtrFromString(path); err == nil {
		pChangeNotify.Call(0x2000, 0x5, uintptr(unsafe.Pointer(p)), 0) // this file has changed
		runtime.KeepAlive(p)
	}
}

// pointLink changes what a shortcut opens and shows; the rest of it stays.
func pointLink(file, exe, icon string) bool {
	var sl, pf *com
	if r, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLink)), uintptr(unsafe.Pointer(&sl))); int32(r) < 0 || sl == nil {
		return false
	}
	defer sl.release()
	if !sl.call(0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&pf))) || pf == nil {
		return false
	}
	defer pf.release()
	name, err1 := windows.UTF16PtrFromString(file)
	to, err2 := windows.UTF16PtrFromString(exe)
	dir, err3 := windows.UTF16PtrFromString(filepath.Dir(exe))
	pic, err4 := windows.UTF16PtrFromString(icon)
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return false
	}
	return pf.call(5, uintptr(unsafe.Pointer(name)), 2) && // to read and write
		sl.call(20, uintptr(unsafe.Pointer(to))) && sl.call(9, uintptr(unsafe.Pointer(dir))) && sl.call(17, uintptr(unsafe.Pointer(pic)), 0) &&
		pf.call(6, uintptr(unsafe.Pointer(name)), 1)
}
