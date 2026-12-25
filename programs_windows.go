package main

// Any program on the PC: the ones in the Start menu, what a shortcut points to, a program's icon, and
// whether it has a window open.

import (
	"image"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	ole32 = windows.NewLazySystemDLL("ole32.dll")
	gdi32 = windows.NewLazySystemDLL("gdi32.dll")

	pCoUninitialize = ole32.NewProc("CoUninitialize")
	pCoCreate       = ole32.NewProc("CoCreateInstance")
	pItemFromName   = shell32.NewProc("SHCreateItemFromParsingName")
	pNameText       = windows.NewLazySystemDLL("shlwapi.dll").NewProc("StrRetToStrW")
	pExtractIcons   = user32.NewProc("PrivateExtractIconsW")
	pDrawIcon       = user32.NewProc("DrawIconEx")
	pDestroyIcon    = user32.NewProc("DestroyIcon")
	pGetDC          = user32.NewProc("GetDC")
	pReleaseDC      = user32.NewProc("ReleaseDC")
	pGetWindow      = user32.NewProc("GetWindow")
	pWindowProcess  = user32.NewProc("GetWindowThreadProcessId")
	pCompatibleDC   = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC       = gdi32.NewProc("DeleteDC")
	pCreateDIB      = gdi32.NewProc("CreateDIBSection")
	pSelect         = gdi32.NewProc("SelectObject")
	pDeleteObject   = gdi32.NewProc("DeleteObject")
	pGetObject      = gdi32.NewProc("GetObjectW")
	pGetDIBits      = gdi32.NewProc("GetDIBits")

	clsidShellLink = guid{0x00021401, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellLink   = guid{0x000214F9, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPersistFile = guid{0x0000010B, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellItem   = guid{0x43826D1E, 0xE718, 0x42EE, [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
	iidShellFolder = guid{0x000214E6, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	bhidFolder     = guid{0x3981E224, 0xF559, 0x11D3, [8]byte{0x8E, 0x3A, 0x00, 0xC0, 0x4F, 0x68, 0x37, 0xD5}}
	iidItemImage   = guid{0xBCC18B79, 0xBA16, 0x442F, [8]byte{0x80, 0xC4, 0x8A, 0x59, 0xC3, 0x0C, 0x46, 0x3B}}
)

// com is an object of Windows'; call uses its nth function.
type com struct{ vtbl *[32]uintptr }

//
//go:uintptrescapes
func (c *com) call(n int, args ...uintptr) bool {
	r, _, _ := syscall.SyscallN(c.vtbl[n], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	return int32(r) >= 0
}
func (c *com) release() { c.call(2) }

// onShell runs fn on a thread that Windows' shell objects can be used on.
func onShell(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if r, _, _ := pCoInitializeEx.Call(0, 2); int32(r) >= 0 {
		defer pCoUninitialize.Call()
	}
	fn()
}

// programs reads the names itself, and only asks Windows for the rest. Each part has a time limit of its
// own, so that one that gets stuck doesn't keep the others from the list.
func programs() []program {
	var dirs []string
	for _, f := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Programs, windows.FOLDERID_CommonPrograms, windows.FOLDERID_Desktop, windows.FOLDERID_PublicDesktop} {
		d, _ := windows.KnownFolderPath(f, 0)
		dirs = append(dirs, d)
	}
	out := append(shortcuts(given(dirs[:2])), desktop(given(dirs[2:]))...)
	store := make(chan []program, 1)
	go func() {
		l, _ := inTime(6*time.Second, storeApps)
		store <- l
	}()
	if l, ok := inTime(6*time.Second, func() []program { return withoutManuals(out) }); ok {
		out = l
	}
	return append(out, <-store...)
}

func given(dirs []string) []string {
	return slices.DeleteFunc(slices.Clone(dirs), func(d string) bool { return d == "" })
}

// withoutManuals drops shortcuts to a document.
func withoutManuals(l []program) (out []program) {
	onShell(func() {
		for _, p := range l {
			if t, _ := target(p.path); !document.MatchString(t) {
				out = append(out, p)
			}
		}
	})
	return
}

// storeApps lists the apps from Microsoft's store: only those have no shortcut.
func storeApps() (out []program) {
	onShell(func() {
		for _, p := range items("shell:AppsFolder") {
			if strings.Contains(p.path, "!") {
				out = append(out, program{p.name, storeApp + p.path[strings.LastIndexByte(p.path, '\\')+1:]})
			}
		}
	})
	return
}

// desktop lists shortcuts on the desktop itself, not in the folders there.
func desktop(dirs []string) (out []program) {
	for _, p := range shortcuts(dirs) {
		for _, d := range dirs {
			if strings.EqualFold(filepath.Dir(p.path), d) && !strings.EqualFold(filepath.Ext(p.path), ".exe") {
				out = append(out, p)
			}
		}
	}
	return
}

// items lists what a folder of the shell holds: the name shown, and the name within that folder.
func items(folder string) (out []program) {
	name, _ := windows.UTF16PtrFromString(folder)
	var item, dir, list *com
	if r, _, _ := pItemFromName.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item))); int32(r) < 0 || item == nil {
		return
	}
	defer item.release()
	if !item.call(3, 0, uintptr(unsafe.Pointer(&bhidFolder)), uintptr(unsafe.Pointer(&iidShellFolder)), uintptr(unsafe.Pointer(&dir))) || dir == nil {
		return
	}
	defer dir.release()
	if !dir.call(4, 0, 0x20|0x40, uintptr(unsafe.Pointer(&list))) || list == nil { // folders and others
		return
	}
	defer list.release()
	for len(out) < 3000 {
		var id unsafe.Pointer
		var n uint32
		if !list.call(3, 1, uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&n))) || n == 0 || id == nil {
			return
		}
		text := func(kind uintptr) string {
			var name [34]uint64 // STRRET
			var p *uint16
			if !dir.call(11, uintptr(id), kind, uintptr(unsafe.Pointer(&name))) {
				return ""
			}
			if r, _, _ := pNameText.Call(uintptr(unsafe.Pointer(&name)), uintptr(id), uintptr(unsafe.Pointer(&p))); int32(r) < 0 || p == nil {
				return ""
			}
			defer windows.CoTaskMemFree(unsafe.Pointer(p))
			return windows.UTF16PtrToString(p)
		}
		p := program{text(1), text(0x8001)} // as shown, and for finding it again
		windows.CoTaskMemFree(id)
		if p.name != "" && p.path != "" && !noProgram.MatchString(p.name) {
			out = append(out, p)
		}
	}
	return
}

type link struct {
	path, args, icon string
	index            int32
}

func readLink(file string) (l link, ok bool) {
	var sl, pf *com
	if r, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLink)), uintptr(unsafe.Pointer(&sl))); int32(r) < 0 || sl == nil {
		return
	}
	defer sl.release()
	if !sl.call(0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&pf))) || pf == nil {
		return
	}
	defer pf.release()
	name, err := windows.UTF16PtrFromString(file)
	if err != nil || !pf.call(5, uintptr(unsafe.Pointer(name)), 0) {
		return
	}
	b := make([]uint16, 4096)
	text := func(n int, third unsafe.Pointer) string {
		b[0] = 0
		if !sl.call(n, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(third), 0) {
			return ""
		}
		s := windows.UTF16ToString(b)
		if x, err := registry.ExpandString(s); err == nil {
			s = x
		}
		return s
	}
	l.path, l.args, l.icon = text(3, nil), text(10, nil), text(16, unsafe.Pointer(&l.index))
	return l, true
}

// target gives the program a shortcut points to and what it hands it; "" when it isn't a shortcut to a file.
func target(path string) (exe, args string) {
	if strings.EqualFold(filepath.Ext(path), ".lnk") {
		onShell(func() {
			l, _ := readLink(path)
			exe, args = l.path, l.args
		})
	}
	return
}

// Their windows can belong to anything (our own apps are drawn in Edge too), so another is simply opened.
var manyFaces = regexp.MustCompile(`(?i)^(msedge|chrome|brave|vivaldi|opera|explorer|cmd|powershell|wscript|rundll32|javaw?|pythonw?)\.exe$`)

// findProgram gives the frontmost window of a program, or 0.
func findProgram(path string) (found uintptr) {
	if isSite(path) {
		return 0
	}
	if t, args := target(path); t != "" {
		if args != "" {
			return 0
		}
		path = t
	}
	if !strings.EqualFold(filepath.Ext(path), ".exe") || manyFaces.MatchString(filepath.Base(path)) {
		return 0
	}
	eachWindow(func(_, title string) bool { return title != "" }, func(h uintptr) {
		if owner, _, _ := pGetWindow.Call(h, 4); found != 0 || owner != 0 {
			return
		}
		var pid uint32
		pWindowProcess.Call(h, uintptr(unsafe.Pointer(&pid)))
		p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			return
		}
		defer windows.CloseHandle(p)
		b := make([]uint16, 4096)
		n := uint32(len(b))
		if windows.QueryFullProcessImageName(p, 0, &b[0], &n) == nil && strings.EqualFold(windows.UTF16ToString(b[:n]), path) {
			found = h
		}
	})
	return
}

// ---- icons

const iconSize = 256

// iconOf gives a program's icon as large as it comes, or nil.
func iconOf(path string) (m image.Image) {
	onShell(func() {
		if x := shellIcon(path); x != nil {
			m = x
			return
		}
		file, index := path, int32(0)
		if l, ok := readLink(path); ok && strings.EqualFold(filepath.Ext(path), ".lnk") {
			if file, index = l.icon, l.index; file == "" {
				file, index = l.path, 0
			}
		}
		if x := fileIcon(file, index); x != nil {
			m = x
		}
	})
	return
}

// shellIcon asks for the icon Explorer shows.
func shellIcon(path string) *image.NRGBA {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	var f *com
	if r, _, _ := pItemFromName.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iidItemImage)), uintptr(unsafe.Pointer(&f))); int32(r) < 0 || f == nil {
		return nil
	}
	defer f.release()
	var bmp uintptr
	if !f.call(3, iconSize|iconSize<<32, 4, uintptr(unsafe.Pointer(&bmp))) || bmp == 0 { // the icon, not a picture of what's inside
		return nil
	}
	defer pDeleteObject.Call(bmp)
	var info struct { // BITMAP
		kind, w, h, line int32
		planes, bits     uint16
		data             uintptr
	}
	if n, _, _ := pGetObject.Call(bmp, unsafe.Sizeof(info), uintptr(unsafe.Pointer(&info))); n == 0 || info.bits != 32 || info.w < 1 || info.h < 1 || info.w > 1024 || info.h > 1024 {
		return nil
	}
	head := bitmapHeader(info.w, info.h)
	b := make([]byte, info.w*info.h*4)
	dc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, dc)
	if n, _, _ := pGetDIBits.Call(dc, bmp, 0, uintptr(info.h), uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&head)), 0); n == 0 {
		return nil
	}
	m, any := image.NewNRGBA(image.Rect(0, 0, int(info.w), int(info.h))), false
	for i := 0; i < len(b); i += 4 {
		a := int(b[i+3])
		if a == 0 {
			continue
		}
		any = true
		for c := range 3 { // blue first, and already multiplied by how solid it is
			m.Pix[i+c] = byte(min(255, int(b[i+2-c])*255/a))
		}
		m.Pix[i+3] = byte(a)
	}
	if !any {
		return nil
	}
	return m
}

type bitmapInfo struct { // BITMAPINFOHEADER, and room for a color
	size          uint32
	w, h          int32
	planes, bits  uint16
	kind, bytes   uint32
	x, y          int32
	used, matters uint32
	color         [4]uint32
}

func bitmapHeader(w, h int32) bitmapInfo {
	return bitmapInfo{size: 40, w: w, h: -h, planes: 1, bits: 32}
} // the top row first

// fileIcon takes an icon out of a program or icon file. It's drawn on black and on white: what differs is
// how see-through it is, which works for old icons too.
func fileIcon(file string, index int32) *image.NRGBA {
	name, err := windows.UTF16PtrFromString(file)
	if err != nil || file == "" {
		return nil
	}
	var icon uintptr
	var id uint32
	if n, _, _ := pExtractIcons.Call(uintptr(unsafe.Pointer(name)), uintptr(index), iconSize, iconSize, uintptr(unsafe.Pointer(&icon)), uintptr(unsafe.Pointer(&id)), 1, 0); icon == 0 || int32(n) < 1 {
		return nil
	}
	defer pDestroyIcon.Call(icon)
	head := bitmapHeader(iconSize, iconSize)
	dc, _, _ := pCompatibleDC.Call(0)
	defer pDeleteDC.Call(dc)
	var bits *[iconSize * iconSize * 4]byte
	bmp, _, _ := pCreateDIB.Call(dc, uintptr(unsafe.Pointer(&head)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil
	}
	old, _, _ := pSelect.Call(dc, bmp)
	var on [2][iconSize * iconSize * 4]byte
	for i, back := range []byte{0, 255} {
		for j := range bits {
			bits[j] = back
		}
		pDrawIcon.Call(dc, 0, 0, icon, iconSize, iconSize, 0, 0, 3)
		on[i] = *bits
	}
	pSelect.Call(dc, old)
	pDeleteObject.Call(bmp)
	m := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	for i := 0; i < len(bits); i += 4 {
		a := 255 - max(0, int(on[1][i+1])-int(on[0][i+1]))
		if a == 0 {
			continue
		}
		for c := range 3 {
			m.Pix[i+c] = byte(min(255, int(on[0][i+2-c])*255/a))
		}
		m.Pix[i+3] = byte(a)
	}
	return m
}
