//go:build !windows

package main

// Only so Terra Nova can be built and tested away from Windows.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// likely looks in TERRANOVA_TEST only.
func likely() ([]root, []string) {
	if d := os.Getenv("TERRANOVA_TEST"); d != "" {
		return []root{{d, 4}}, nil
	}
	return nil, nil
}

// about reads the test files, which hold a name and perhaps a version after a bar.
func about(p string) (name, version string) {
	b, _ := os.ReadFile(p)
	name, version, _ = strings.Cut(strings.TrimSpace(string(b)), "|")
	if strings.HasPrefix(name, "<") {
		return "", ""
	}
	return
}

// programs lists TERRANOVA_PROGRAMS; a program's icon is the picture beside it.
func programs() []program {
	if d := os.Getenv("TERRANOVA_PROGRAMS"); d != "" {
		return shortcuts([]string{d})
	}
	return nil
}

func iconOf(p string) image.Image {
	b, err := os.ReadFile(p + ".png")
	if err != nil {
		return nil
	}
	m, _ := png.Decode(bytes.NewReader(b))
	return m
}

func target(string) (path, args string) { return "", "" }
func findProgram(string) uintptr        { return 0 }

func launch(p string) error {
	if strings.Contains(filepath.Base(filepath.Dir(p)), "broken") {
		return errors.New("The file is damaged.")
	}
	fmt.Println("open", p)
	return nil
}
func pickFile(_, _, _, _ string) string            { return os.Getenv("TERRANOVA_PICK") }
func openWindow(url, _ string) error               { fmt.Println(url); return nil }
func findWindow(func(string, string) bool) uintptr { return 0 }
func raise(uintptr)                                {}
func oursInFront() bool                            { return false }
func watchWindows(*Frames)                         {}
func prepare()                                     {}
func flash(uintptr)                                {}
func play(wav []byte)                              { fmt.Println("chime") }
func refreshIcons()                                {}
func showError(s string)                           { fmt.Fprintln(os.Stderr, s) }
