package app

import (
	"testing"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo/ui"
)

func shortcutScreen(t *testing.T, registry testHotkeys) *screen {
	t.Helper()
	testConfig(t)
	a := New()
	a.keys = &hotkey{registry: registry, toggle: func() {}}
	t.Cleanup(a.keys.release)
	s := launch(t, a)
	s.Resize(800, 488)
	s.click("设置")
	s.Scroll(s.bounds("设置选项").Center(), 0, 1000)
	s.settle()
	return s
}

func TestShortcutRecorderSettings(t *testing.T) {
	s := shortcutScreen(t, testHotkeys{})
	original := settings.Default().Shortcut
	key, err := ui.ParseKeyShortcut(original)
	if err != nil {
		t.Fatal(err)
	}
	s.want("面板快捷键", key.String(), "禁用", "恢复默认")
	s.click("面板快捷键")
	s.key(ui.KeyJ)
	if !s.CapturingKeys() || s.a.keys.active != "" || s.a.prefs.Peek().Shortcut != original {
		t.Fatal("typing a plain letter must leave the recorder listening and the global shortcut paused")
	}
	s.key(ui.KeyEscape)
	if s.CapturingKeys() || s.a.keys.active != key.Accelerator() || !s.a.settingsOpen.Peek() {
		t.Fatal("Escape must cancel just the recording and restore the binding")
	}
	next := ui.KeyShortcut{Mods: ui.Alt | ui.Shift, Key: ui.KeyF8}
	s.click("面板快捷键")
	s.Key(next.Mods, next.Key)
	s.settle()
	finishPreferences(t, s)
	s.want(next.String())
	if s.a.keys.active != next.Accelerator() || launch(t, New()).a.prefs.Peek().Shortcut != next.Accelerator() {
		t.Fatal("recorded shortcut not active or not restored on restart")
	}
	s.click("禁用")
	s.want("已禁用")
	if s.a.prefs.Peek().Shortcut != "" || s.a.keys.active != "" {
		t.Fatal("disable kept the shortcut")
	}
	s.click("恢复默认")
	s.want(key.String())
	if s.a.prefs.Peek().Shortcut != original || s.a.keys.active != key.Accelerator() {
		t.Fatal("default shortcut did not return")
	}
	s.click("面板快捷键")
	s.key(ui.KeyBackspace)
	finishPreferences(t, s)
	if s.a.keys.active != "" || launch(t, New()).a.prefs.Peek().Shortcut != "" {
		t.Fatal("cleared shortcut returned on restart")
	}
}

func TestShortcutRecorderConflictAndSync(t *testing.T) {
	taken := ui.KeyShortcut{Mods: ui.Alt | ui.Shift, Key: ui.KeyF9}
	registry := testHotkeys{taken.Accelerator(): func() {}}
	s := shortcutScreen(t, registry)
	old := s.a.prefs.Peek()
	previous := s.a.keys.active
	s.click("面板快捷键")
	s.Key(taken.Mods, taken.Key)
	s.settle()
	if !s.HasText("占用") || !s.HasText("请换") || s.a.prefs.Peek() != old || s.a.keys.active != previous {
		t.Fatalf("expected a visible conflict and the old binding, got %v", s.Texts())
	}
	if s.HasExactText(taken.String()) || len(registry) != 2 {
		t.Fatal("conflict changed the recorder or another application's shortcut")
	}
	next := old
	next.Shortcut = "F8"
	s.a.changeSettings(next)
	s.settle()
	s.want("F8")
	if s.HasText("占用") {
		t.Fatal("registration error remained after a successful change")
	}
	s.click("面板快捷键")
	s.click("完成")
	finishPreferences(t, s)
	if s.a.keys.recording || s.CapturingKeys() || s.a.keys.active != next.Shortcut {
		t.Fatal("closing settings left the global shortcut paused")
	}
}
