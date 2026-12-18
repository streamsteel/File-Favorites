package app

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type testHotkeys map[string]func()

func (r testHotkeys) Register(s string, fn func()) error {
	if _, ok := r[s]; ok {
		return errors.New("occupied")
	}
	r[s] = fn
	return nil
}

func (r testHotkeys) Unregister(s string) { delete(r, s) }

func TestShortcutRegistration(t *testing.T) {
	r := testHotkeys{}
	pressed := 0
	k := hotkey{registry: r, toggle: func() { pressed++ }}
	taken, _ := ui.ParseKeyShortcut("Ctrl+Shift+Y")
	r[taken.Accelerator()] = func() {}
	for _, tc := range []struct {
		value string
		fail  bool
		count int
	}{
		{settings.Default().Shortcut, false, 2},
		{"Ctrl+Shift+Y", true, 2}, {"plain invalid", true, 2}, {"Q", true, 2},
		{"Ctrl+Alt+K", false, 2}, {"Ctrl+Alt+K", false, 2}, {"", false, 1},
	} {
		old := k.active
		err := k.bind(tc.value)
		if (err != nil) != tc.fail || tc.fail && k.active != old || len(r) != tc.count {
			t.Fatalf("%+v: %q, %v", tc, k.active, err)
		}
		if k.active != "" {
			r[k.active]()
		}
	}
	if pressed != 6 || k.active != "" {
		t.Fatal(pressed, k.active)
	}
}

func TestShortcutConflict(t *testing.T) {
	testConfig(t)
	a := New()
	a.keys = &hotkey{registry: mygo.GlobalShortcut, toggle: func() {}}
	t.Cleanup(a.keys.release)
	s := launch(t, a)
	old := a.prefs.Peek()
	if !mygo.GlobalShortcut.IsRegistered(old.Shortcut) {
		t.Fatal(a.shortcutIssue.Peek())
	}
	const other = "Alt+Shift+F9"
	if err := mygo.GlobalShortcut.Register(other, func() {}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mygo.GlobalShortcut.Unregister(other) })
	a.recordingShortcut(true)
	next := old
	next.Shortcut = other
	a.changeSettings(next)
	a.recordingShortcut(false)
	if a.prefs.Peek() != old || !mygo.GlobalShortcut.IsRegistered(old.Shortcut) || !strings.Contains(a.shortcutIssue.Peek(), "占用") {
		t.Fatal(a.prefs.Peek(), a.shortcutIssue.Peek())
	}
	next.Shortcut = ""
	a.changeSettings(next)
	finishPreferences(t, s)
	if a.shortcutIssue.Peek() != "" || a.keys.active != "" || !mygo.GlobalShortcut.IsRegistered(other) {
		t.Fatal("disable removed someone else's shortcut")
	}
}

func TestShortcutRetryAndSaveFailure(t *testing.T) {
	testConfig(t)
	code, _ := ui.ParseKeyShortcut(settings.Default().Shortcut)
	reg := testHotkeys{code.Accelerator(): func() {}}
	a := New()
	a.keys = &hotkey{registry: reg, toggle: func() {}}
	s := launch(t, a)
	if a.keys.active != "" || a.shortcutIssue.Peek() == "" {
		t.Fatal("silent startup failure")
	}
	delete(reg, code.Accelerator())
	a.changeSettings(a.prefs.Peek())
	if a.keys.active != code.Accelerator() || a.shortcutIssue.Peek() != "" {
		t.Fatal("retry failed")
	}
	if err := os.Mkdir(a.settingsPath, 0700); err != nil {
		t.Fatal(err)
	}
	next := a.prefs.Peek()
	next.Shortcut = "Alt+Shift+F8"
	a.changeSettings(next)
	reg[code.Accelerator()] = func() {}
	finishPreferences(t, s)
	if a.keys.active != "" || len(reg) != 1 || a.shortcutIssue.Peek() == "" || a.prefs.Peek() != a.saved {
		t.Fatal("unsaved shortcut stayed active", a.keys.active)
	}
}
