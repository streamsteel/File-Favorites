package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/testutil"
)

func isolated(t *testing.T) string {
	t.Helper()
	want := filepath.Join(t.TempDir(), "收藏", "favorites.json")
	t.Setenv(Env, want)
	got, err := Path()
	if err != nil || got != want {
		t.Fatalf("Path: %q %v", got, err)
	}
	return got
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func catalog(t *testing.T) model.Config {
	t.Helper()
	c := model.Empty()
	id, err := c.SaveGroup("", "文档")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Add([]model.File{{Path: filepath.Join(t.TempDir(), "report.pdf")}}, id); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestRoundTrip(t *testing.T) {
	p := isolated(t)
	c, b, err := Load(p)
	if err != nil || b != "" || !reflect.DeepEqual(c, model.Empty()) {
		t.Fatalf("%+v %q %v", c, b, err)
	}
	for _, c := range []model.Config{model.Empty(), catalog(t)} {
		if err := Save(p, c); err != nil {
			t.Fatal(err)
		}
		data := read(t, p)
		if !bytes.Contains(data, []byte("\n  \"version\": 1")) || !bytes.HasSuffix(data, []byte("\n")) {
			t.Fatal(string(data))
		}
		got, b, err := Load(p)
		if err != nil || b != "" {
			t.Fatalf("load backup %q: %v", b, err)
		}
		testutil.AssertCatalog(t, got, c)
	}
	previous := read(t, p)
	bad := catalog(t)
	bad.Items[0].Path = "invalid"
	if Save(p, bad) == nil || !bytes.Equal(previous, read(t, p)) {
		t.Fatal("invalid save overwrote original")
	}
	if err := Save(filepath.Dir(p), model.Empty()); err == nil {
		t.Fatal("rename onto directory succeeded")
	}
	if tmp, err := filepath.Glob(filepath.Join(filepath.Dir(filepath.Dir(p)), ".favorites-*.tmp")); err != nil || len(tmp) != 0 {
		t.Fatalf("leaked temp: %v %v", tmp, err)
	}
	if _, _, err := Load(filepath.Dir(p)); err == nil {
		t.Fatal("directory silently recovered")
	}
}

func TestRoundTripTimeZones(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
	}{{"local-zero", 0}, {"positive", 8 * 3600}, {"negative", -3*3600 - 1800}} {
		t.Run(tc.name, func(t *testing.T) {
			p := isolated(t)
			c := catalog(t)
			when := time.Date(2026, 12, 18, 12, 30, 45, 123456789, time.FixedZone(tc.name, tc.offset))
			c.Items[0].CreatedAt = when
			if err := Save(p, c); err != nil {
				t.Fatal(err)
			}
			got, backup, err := Load(p)
			if err != nil || backup != "" {
				t.Fatalf("load backup %q: %v", backup, err)
			}
			testutil.AssertCatalog(t, got, c)
			if !got.Items[0].CreatedAt.Equal(when) {
				t.Fatal("timestamp changed during round trip")
			}
		})
	}
}

func TestCorruptRecoveryAndImportIsolation(t *testing.T) {
	pristine, err := json.Marshal(catalog(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, data string }{
		{"syntax", "{broken\n "}, {"null", "null"}, {"version", `{"version":2,"items":[],"groups":[]}`},
		{"missing field", strings.Replace(string(pristine), `"note":"",`, "", 1)},
		{"null order", strings.Replace(string(pristine), `"order":0`, `"order":null`, 1)},
		{"trailing", string(pristine) + "{}"}, {"invalid utf8", "\xff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := isolated(t)
			if err := Save(p, model.Empty()); err != nil {
				t.Fatal(err)
			}
			write(t, p, []byte(tc.data))
			if _, err := Import(p, model.Empty(), Replace); err == nil || string(read(t, p)) != tc.data {
				t.Fatal("invalid import changed input")
			}
			c, backup, err := Load(p)
			if err != nil || !strings.HasPrefix(backup, p+".broken-") || !reflect.DeepEqual(c, model.Empty()) {
				t.Fatalf("backup %q, %v", backup, err)
			}
			if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("old location: %v", err)
			}
			if err := Save(p, c); err != nil || string(read(t, backup)) != tc.data {
				t.Fatalf("backup lost: %v", err)
			}
		})
	}
}

func TestImportAndExport(t *testing.T) {
	p := isolated(t)
	local := catalog(t)
	remote := catalog(t)
	remote.Groups[0].ID = local.Groups[0].ID
	remote.Groups[0].Name = "外部"
	remote.Items[0].ID = local.Items[0].ID
	remote.Items[0].GroupID = remote.Groups[0].ID
	same, err := remote.SaveGroup("", local.Groups[0].Name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := remote.Add([]model.File{{Path: local.Items[0].Path}, {Path: t.TempDir(), IsDir: true}}, same); err != nil {
		t.Fatal(err)
	}
	remote.Items[1].Name = "duplicate"
	if err := Export(p, remote); err != nil {
		t.Fatal(err)
	}
	original := local.Clone()
	for _, tc := range []struct {
		name string
		mode Mode
	}{{"merge", Merge}, {"replace", Replace}} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Import(p, local, tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			if err := got.Normalize(); err != nil {
				t.Fatal(err)
			}
			if tc.mode == Replace {
				testutil.AssertCatalog(t, got, remote)
			} else if len(got.Items) != 3 || len(got.Groups) != 2 || got.Items[0] != local.Items[0] || got.Items[1].GroupID == local.Groups[0].ID || got.Items[2].GroupID != local.Groups[0].ID {
				t.Fatalf("bad merge: %+v", got)
			}
			if !reflect.DeepEqual(local, original) {
				t.Fatal("import changed live config")
			}
		})
	}
	source := local.Items[0].Path
	write(t, source, []byte("original"))
	if err := Export(source, local); err == nil || string(read(t, source)) != "original" {
		t.Fatal("overwrote favorite")
	}
}
func TestUserConfigPath(t *testing.T) {
	root := t.TempDir()
	t.Setenv(Env, "")
	for _, key := range []string{"HOME", "AppData", "XDG_CONFIG_HOME"} {
		t.Setenv(key, root)
	}
	dir, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(dir, root) {
		t.Fatalf("isolated UserConfigDir: %q, %v", dir, err)
	}
	got, err := Path()
	if err != nil || got != filepath.Join(dir, "FileFavorites", "favorites.json") {
		t.Fatalf("path %q, %v", got, err)
	}
}
