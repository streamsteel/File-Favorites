package app

import (
	"runtime"
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
)

func finishPreferences(t *testing.T, s *screen) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for s.a.Saving() {
		if time.Now().After(deadline) {
			t.Fatal("settings write did not finish")
		}
		runtime.Gosched()
		s.Frame()
	}
}

func TestSettingsViewAndRestart(t *testing.T) {
	apptest.Reset()
	t.Cleanup(func() {
		if err := mygo.App.SetOpenAtLogin(false); err != nil {
			t.Error(err)
		}
		mygo.Theme.SetSource(mygo.ThemeSystem)
	})
	testConfig(t)
	s := launch(t, New())
	if s.bounds("设置").Y <= s.bounds("新建分组").Y {
		t.Fatal("expected settings below new group")
	}
	s.click("设置")
	s.want("完成", "跟随系统", "浅色", "深色", "透明度", "大小", "56 dp", "100%")
	for _, tc := range []struct{ name, theme string }{
		{"浅色", "light"}, {"跟随系统", "system"}, {"深色", "dark"},
	} {
		s.click(tc.name)
		if got := s.a.prefs.Peek().Theme; got != tc.theme {
			t.Fatalf("%s selected %q", tc.name, got)
		}
	}
	s.click("显示悬浮球")
	s.click("靠边半隐藏")
	s.click("悬浮球大小")
	s.key(ui.KeyEnd)
	s.click("悬浮球透明度")
	s.key(ui.KeyHome)
	s.want("72 dp", "40%")
	s.click("开机启动")
	s.click("关闭主窗口时最小化到托盘")
	s.click("完成")
	finishPreferences(t, s)
	want := settings.Default()
	want.Theme, want.Size, want.Opacity = "dark", 72, 40
	want.Enabled, want.HalfHide, want.Login, want.CloseToTray = false, false, true, false
	if got := s.a.prefs.Peek(); got != want || !mygo.App.OpenAtLogin() || s.a.settingsOpen.Peek() {
		t.Fatalf("settings after edits %#v, expected %#v", got, want)
	}
	again := launch(t, New())
	again.click("设置")
	if got := again.a.prefs.Peek(); got != want || !again.Checked("开机启动") || again.Checked("显示悬浮球") {
		t.Fatalf("settings after restart %#v, expected %#v", got, want)
	}
	again.want("72 dp", "40%")
	again.key(ui.KeyEscape)
	if again.a.settingsOpen.Peek() {
		t.Fatal("escape did not dismiss settings")
	}
}

func TestCompactSettingsAndExternalChange(t *testing.T) {
	testConfig(t)
	s := launch(t, New())
	s.Resize(800, 488)
	s.click("设置")
	if rect := s.bounds("应用设置"); rect.Y < 0 || rect.Y+rect.H > 488 {
		t.Fatalf("dialog outside window: %+v", rect)
	}
	// A tray command while the settings dialog is visible.
	c := s.a.prefs.Peek()
	c.Enabled = false
	s.a.changeSettings(c)
	s.settle()
	if s.Checked("显示悬浮球") {
		t.Fatal("switch did not follow external preference change")
	}
	s.Scroll(s.bounds("设置选项").Center(), 0, 500)
	s.settle()
	s.click("关闭主窗口时最小化到托盘")
	s.click("完成")
	finishPreferences(t, s)
	if got := s.a.prefs.Peek(); got.CloseToTray || got.Enabled {
		t.Fatalf("changes lost: %+v", got)
	}
}
