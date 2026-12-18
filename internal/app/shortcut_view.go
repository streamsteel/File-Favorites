package app

import (
	"github.com/streamsteel/File-Favorites/internal/settings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) shortcutSettings() {
	key := ui.NewSignal(ui.KeyShortcut{})
	syncKey := func(text string) {
		parsed, err := ui.ParseKeyShortcut(text)
		if err != nil {
			// Registration reports the error below. Keep the field editable.
			parsed = ui.KeyShortcut{}
		}
		key.Set(parsed)
	}
	ui.Watch(func() string { return a.prefs.Get().Shortcut }, func(text, _ string) { syncKey(text) })
	change := func(text string) {
		next := a.prefs.Peek()
		next.Shortcut = text
		a.changeSettings(next)
		// If registration failed the preferences may not have changed.
		syncKey(a.prefs.Peek().Shortcut)
	}

	settingsSection("全局快捷键", func() {
		ui.Row().Style(row, s.Height(44)).Children(func() {
			ui.Text("展开或收起面板").Style(body, s.NoShrink(true))
			// ShortcutRecorder ends recording on blur and on component cleanup.
			rec := ui.ShortcutRecorder(key).Label("面板快捷键").Placeholder("已禁用").
				OnRecording(a.recordingShortcut)
			rec.Style(s.Grow(1))
			rec.OnChange(func() { change(key.Peek().Accelerator()) })
			action := s.Of(rounded, flat, s.Height(36), s.Padding(0, 10), s.TextColor(primary), s.NoShrink(true))
			ui.Button("禁用").Style(action).Disabled(func() bool { return a.prefs.Get().Shortcut == "" }).
				OnClick(func() { change("") })
			ui.Button("恢复默认").Style(action).OnClick(func() { change(settings.Default().Shortcut) })
		})
		ui.Text("点击录制框后按下组合键，按 Esc 取消").Style(caption)
		ui.Show(func() bool { return a.shortcutIssue.Get() != "" }, func() {
			msg := ui.Text(a.shortcutIssue).Style(s.PaddingTop(6), s.FontSize(13), s.LineHeight(1.4),
				s.TextColor(s.Palette.Danger))
			msg.ScrollIntoView(ui.ScrollIntoViewOptions{})
		})
	})
}
