package platform

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProgram(t *testing.T) {
	for _, test := range []struct{ os, exts string }{
		{"windows", "exe bat cmd ps1 msi com scr lnk vbs js msp reg"},
		{"darwin", "app command sh bash zsh py pkg scpt workflow"},
	} {
		for _, ext := range strings.Fields(test.exts) {
			t.Run(test.os+"-"+ext, func(t *testing.T) {
				if !program(test.os, "Any."+strings.ToUpper(ext), 0644) {
					t.Fatal("missing confirmation")
				}
			})
		}
	}
	for _, tc := range []struct {
		name, system, path string
		mode               fs.FileMode
		want               bool
	}{
		{"directory", "darwin", "Project", fs.ModeDir | 0755, false},
		{"bundle", "darwin", "Risk.APP", fs.ModeDir | 0755, true},
		{"unix", "darwin", "installer", 0755, true},
		{"normal", "darwin", "a.pdf", 0644, false},
		{"windows normal", "windows", "a.txt", 0666, false},
		{"windows trailing space", "windows", "a.exe. ", 0666, true},
		{"folder with extension", "windows", "a.exe", fs.ModeDir | 0755, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if program(tc.system, tc.path, tc.mode) != tc.want {
				t.Fatal(tc)
			}
		})
	}
}

func TestCheckSymlink(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS symlink")
	}
	d := t.TempDir()
	link := filepath.Join(d, "safe.txt")
	if err := os.Mkdir(filepath.Join(d, "Target.app"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("Target.app", link); err != nil {
		t.Fatal(err)
	}
	if ask, err := CheckOpen(link); err != nil || !ask {
		t.Fatalf("alias: %v %v", ask, err)
	}
}
