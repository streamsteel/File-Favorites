package platform

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
)

func TestMain(m *testing.M) { os.Exit(apptest.Run(m)) }

func TestPickerOptions(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name      string
		directory bool
		paths     []string
	}{
		{"多选文件", false, []string{filepath.Join(dir, "A"), filepath.Join(dir, "B.pdf")}},
		{"多选目录", true, []string{dir, t.TempDir()}}, {"取消", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apptest.Reset()
			apptest.AnswerOpen(tc.paths)
			got, err := (Native{}).Pick(Picker{Title: tc.name, Directory: tc.directory, Multiple: true})
			if err != nil || !slices.Equal(got, tc.paths) {
				t.Fatalf("got %q %v", got, err)
			}
			dialogs := apptest.Dialogs()
			if len(dialogs) != 1 || dialogs[0].Open == nil || !dialogs[0].Answered {
				t.Fatal(dialogs)
			}
			o := dialogs[0].Open
			if !o.Multiple || o.Directory != tc.directory || o.Title != tc.name || len(o.Filters) != 0 {
				t.Fatalf("options: %+v", o)
			}
		})
	}
}

func TestSystemOperations(t *testing.T) {
	apptest.Reset()
	d := Native{}
	file := filepath.Join(t.TempDir(), "文件.json")
	if err := os.WriteFile(file, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	apptest.AnswerOpen([]string{file})
	apptest.AnswerSave(file)
	if got, err := d.Pick(Picker{Title: "导入配置", JSON: true}); err != nil || !slices.Equal(got, []string{file}) {
		t.Fatalf("open: %q %v", got, err)
	}
	if got, err := d.SaveAs(); err != nil || got != file {
		t.Fatalf("save: %q %v", got, err)
	}
	dialogs := apptest.Dialogs()
	if len(dialogs) != 2 || dialogs[0].Open.Multiple || dialogs[0].Open.Directory || dialogs[1].Save.DefaultPath != "favorites.json" {
		t.Fatal(dialogs)
	}
	for _, filters := range [][]mygo.FileFilter{dialogs[0].Open.Filters, dialogs[1].Save.Filters} {
		if len(filters) != 1 || !slices.Equal(filters[0].Extensions, []string{"json"}) {
			t.Fatal(filters)
		}
	}
	if err := d.Copy(file); err != nil || mygo.Clipboard.ReadText() != file {
		t.Fatalf("copy: %v", err)
	}
	if err := d.Open(file); err != nil {
		t.Fatal(err)
	}
	if err := d.Reveal(file); err != nil || !slices.Equal(apptest.Revealed(), []string{file}) {
		t.Fatalf("reveal: %v", err)
	}
	apptest.FailReveals(os.ErrPermission)
	t.Cleanup(func() { apptest.FailReveals(nil) })
	if err := d.Reveal(file); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("reveal error: %v", err)
	}
	if len(apptest.Trashed()) != 0 || len(apptest.Launches()) != 0 {
		t.Fatal("unexpected destructive action or executable launch")
	}
}
