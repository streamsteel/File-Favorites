package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/settings"
)

func TestSettingsPath(t *testing.T) {
	favorites := isolated(t)
	dir := filepath.Dir(favorites)
	for _, path := range []string{"", "relative.json", filepath.Join(dir, "settings.json"), filepath.Join(dir, "Settings.JSON")} {
		if got, err := SettingsPath(path); err == nil || got != "" {
			t.Fatalf("SettingsPath(%q) = %q, %v", path, got, err)
		}
	}
	if err := Save(favorites, catalog(t)); err != nil {
		t.Fatal(err)
	}
	original := read(t, favorites)
	alias := filepath.Join(dir, "settings.json")
	if err := os.Link(favorites, alias); err != nil {
		t.Fatal(err)
	}
	if path, err := SettingsPath(favorites); err == nil || path != "" {
		t.Fatalf("accepted catalog alias %q: %v", path, err)
	}
	if !bytes.Equal(original, read(t, favorites)) || !bytes.Equal(original, read(t, alias)) {
		t.Fatal("settings lookup changed catalog")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	favorites := isolated(t)
	path, err := SettingsPath(favorites)
	if err != nil || path != filepath.Join(filepath.Dir(favorites), "settings.json") {
		t.Fatalf("settings path %q: %v", path, err)
	}
	if got, backup, err := LoadSettings(path); err != nil || backup != "" || got != settings.Default() {
		t.Fatalf("missing settings: %+v %q %v", got, backup, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reading defaults created a file: %v", err)
	}
	c := settings.Default()
	if err := SaveSettings(path, c); err != nil {
		t.Fatal(err)
	}
	if err := Save(favorites, catalog(t)); err != nil {
		t.Fatal(err)
	}
	original := read(t, favorites)
	if got, err := SettingsPath(favorites); err != nil || got != path {
		t.Fatalf("existing settings %q: %v", got, err)
	}
	c.Enabled, c.CloseToTray, c.HalfHide, c.Login = false, false, false, true
	c.Shortcut, c.Size, c.Theme, c.Opacity = "", 40, "dark", 45
	c.Position = settings.Position{Placed: true, DisplayID: 1<<55 + 51, X: -2160, Y: -100, Edge: "left"}
	if err := SaveSettings(path, c); err != nil {
		t.Fatal(err)
	}
	if got, backup, err := LoadSettings(path); err != nil || backup != "" || got != c {
		t.Fatalf("round trip: %+v %q %v", got, backup, err)
	}
	saved := read(t, path)
	if _, err := Import(path, model.Empty(), Replace); err == nil {
		t.Fatal("import accepted settings as a catalog")
	}
	c.Size = 0
	if err := SaveSettings(path, c); err == nil {
		t.Fatal("invalid settings saved")
	}
	if !bytes.Equal(saved, read(t, path)) || !bytes.Equal(original, read(t, favorites)) {
		t.Fatal("failed save or import modified stored data")
	}
}

func TestRecoverSettings(t *testing.T) {
	valid, err := json.Marshal(settings.Default())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, data string }{
		{"syntax", "{\n  broken"}, {"null", "null"}, {"utf8", "\xff"},
		{"version", strings.Replace(string(valid), `"version":1`, `"version":2`, 1)},
		{"range", strings.Replace(string(valid), `"size":56`, `"size":400`, 1)},
		{"wrong type", strings.Replace(string(valid), `"size":56`, `"size":"56"`, 1)},
		{"missing switch", strings.Replace(string(valid), `"login":false,`, "", 1)},
		{"null edge", strings.Replace(string(valid), `"edge":""`, `"edge":null`, 1)},
		{"missing x", strings.Replace(string(valid), `"x":0,`, "", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			favorites := isolated(t)
			if err := Save(favorites, catalog(t)); err != nil {
				t.Fatal(err)
			}
			original := read(t, favorites)
			path, err := SettingsPath(favorites)
			if err != nil {
				t.Fatal(err)
			}
			write(t, path, []byte(tc.data))
			got, backup, err := LoadSettings(path)
			if err != nil || !strings.HasPrefix(backup, path+".broken-") || got != settings.Default() {
				t.Fatalf("recovery: %+v %q %v", got, backup, err)
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("old location: %v", err)
			}
			if err := SaveSettings(path, got); err != nil {
				t.Fatal(err)
			}
			if string(read(t, backup)) != tc.data || !bytes.Equal(original, read(t, favorites)) {
				t.Fatal("recovery modified backup or catalog")
			}
		})
	}
}

func TestSettingsIOFailure(t *testing.T) {
	path, err := SettingsPath(isolated(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if _, backup, err := LoadSettings(path); err == nil || backup != "" {
		t.Fatalf("unexpected recovery: %q %v", backup, err)
	}
	if err := SaveSettings(path, settings.Default()); err == nil {
		t.Fatal("saving over a directory succeeded")
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != 1 || !files[0].IsDir() {
		t.Fatalf("leaked temporary files: %v %v", files, err)
	}
}
