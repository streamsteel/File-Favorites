package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/store"
)

func TestPreferenceWriteRollback(t *testing.T) {
	path := testConfig(t)
	s := launch(t, New())
	p := s.a.saved
	if err := os.Mkdir(filepath.Join(filepath.Dir(path), "settings.json"), 0700); err != nil {
		t.Fatal(err)
	}
	s.click("设置")
	s.click("显示悬浮球")
	finishPreferences(t, s)
	if s.a.prefs.Peek() != p || !strings.Contains(s.a.issue.Peek(), "未保存") {
		t.Fatalf("lost rollback: %+v / %s", s.a.prefs.Peek(), s.a.issue.Peek())
	}
}

func TestSettingsSourceProtected(t *testing.T) {
	path := testConfig(t)
	dst, err := store.SettingsPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("personal file"), 0600); err != nil {
		t.Fatal(err)
	}
	p := loadPreferences(dst, nil, model.Config{Items: []model.Item{{Path: dst}}})
	b, err := os.ReadFile(dst)
	if err != nil || string(b) != "personal file" || p.path != "" || p.warning == "" {
		t.Fatal(p, err)
	}
}

func TestRejectOverlappingConfigBeforeRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv(store.Env, path)
	const data = `{"enabled":true}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	s := launch(t, New())
	got, err := os.ReadFile(path)
	if !strings.Contains(s.a.issue.Peek(), "重名") || err != nil || string(got) != data {
		t.Fatal(s.a.issue.Peek(), err, string(got))
	}
}

func TestConfigurationFilesCannotBecomeFavorites(t *testing.T) {
	path := testConfig(t)
	if err := store.Save(path, model.Empty()); err != nil {
		t.Fatal(err)
	}
	s := launch(t, New())
	p := s.a.prefs.Peek()
	p.HalfHide = false
	s.a.changeSettings(p)
	finishPreferences(t, s)
	for _, src := range []string{path, s.a.settingsPath} {
		before, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		alias := filepath.Join(t.TempDir(), "alias.json")
		if err := os.Link(src, alias); err != nil {
			t.Fatal(err)
		}
		for _, candidate := range []string{src, alias} {
			if !s.DropFiles(s.bounds("收藏区域").Center(), candidate) {
				t.Fatal("drop not delivered")
			}
			s.settle()
			if !s.HasText("收藏源文件") || len(s.a.data.Peek().config.Items) != 0 {
				t.Fatal(s.Texts())
			}
			s.click("知道了")
			after, err := os.ReadFile(src)
			if err != nil || string(after) != string(before) {
				t.Fatal("config was overwritten", err)
			}
		}
	}
}
