package app

import (
	"slices"
	"strconv"

	"github.com/streamsteel/File-Favorites/internal/settings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var gearIcon = lineIcon("M10 3h4l.6 2.5 2 .9 2.3-1.2 2 3.5-1.8 1.7v3.2l1.8 1.7-2 3.5-2.3-1.2-2 .9L14 21h-4l-.6-2.5-2-.9-2.3 1.2-2-3.5 1.8-1.7v-3.2L3.1 8.7l2-3.5 2.3 1.2 2-.9Z M15.3 12a3.3 3.3 0 1 1-6.6 0 3.3 3.3 0 1 1 6.6 0")

func (a *App) settingsButton() {
	ui.Button("").Label("设置").Style(rounded, flat, s.TextColor(muted), s.Gap(8), s.NoShrink(true)).
		OnClick(func() { a.settingsOpen.Set(true) }).Children(func() {
		icon(gearIcon, 20)
		ui.Text("设置")
	})
}

func (a *App) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		size := ui.Current().Size()
		panel.Label("应用设置").Style(dialogStyle, s.Width(528), s.Padding(20, 24, 24), s.TextColor(ink))
		ui.Row().Style(row, s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("设置").Style(dialogTitle)
			ui.PrimaryButton("完成").Style(rounded).OnClick(func() { a.settingsOpen.Set(false) })
		})
		ui.ScrollView().Label("设置选项").Style(s.Gap(16), s.Padding(0, 8, 4, 0),
			s.MaxHeight(func() float32 { return size.Get().Height - 148 })).Children(a.settingsControls)
	})
}

func (a *App) settingsControls() {
	themes := []string{"system", "light", "dark"}
	theme := ui.NewSignal(0)
	enabled, halfHide := ui.NewSignal(false), ui.NewSignal(false)
	login, tray := ui.NewSignal(false), ui.NewSignal(false)
	diameter, opacity := ui.NewSignal(0.0), ui.NewSignal(0.0)

	// Watch also follows tray commands and failed saves. OnChange fires only
	// for user edits, so syncing the controls never writes the settings back.
	syncControls := func(c settings.Config) {
		theme.Set(max(0, slices.Index(themes, c.Theme)))
		enabled.Set(c.Enabled)
		halfHide.Set(c.HalfHide)
		login.Set(c.Login)
		tray.Set(c.CloseToTray)
		diameter.Set(float64(c.Size))
		opacity.Set(float64(c.Opacity))
	}
	ui.Watch(a.prefs.Get, func(c, _ settings.Config) { syncControls(c) })
	change := func() {
		next := a.prefs.Peek()
		next.Theme = themes[theme.Peek()]
		next.Enabled, next.HalfHide = enabled.Peek(), halfHide.Peek()
		next.Login, next.CloseToTray = login.Peek(), tray.Peek()
		next.Size, next.Opacity = int(diameter.Peek()), int(opacity.Peek())
		a.changeSettings(next)
		syncControls(a.prefs.Peek())
	}
	toggle := func(on *ui.Signal[bool], label string) {
		ui.Switch(on, label).Style(s.Reverse(true), s.Justify(s.SpaceBetween), s.Height(40),
			s.Width(s.Fill), s.Cursor(s.CursorPointer)).OnChange(change)
	}
	settingsSection("外观", func() {
		ui.Segmented(theme, "跟随系统", "浅色", "深色").FillEqually().Label("主题").OnChange(change)
	})
	settingsSection("桌面悬浮球", func() {
		toggle(enabled, "显示悬浮球")
		toggle(halfHide, "靠边半隐藏")
		settingsSlider("大小", " dp", diameter, settings.MinSize, settings.MaxSize, change)
		settingsSlider("透明度", "%", opacity, settings.MinOpacity, settings.MaxOpacity, change)
	})
	settingsSection("启动与托盘", func() {
		toggle(login, "开机启动")
		ui.Text("登录后在后台启动，不打开主窗口").Style(caption)
		toggle(tray, "关闭主窗口时最小化到托盘")
	})
	a.shortcutSettings()
}

func settingsSection(title string, controls func()) {
	ui.Column().Style(s.NoShrink(true), s.Gap(6)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(primary), s.PaddingLeft(4))
		ui.Column().Style(s.Background(tile), s.Radius(16), s.Padding(8, 16)).Children(controls)
	})
}

func settingsSlider(label, unit string, value *ui.Signal[float64], low, high float64, change func()) {
	ui.Row().Style(row, s.Height(40)).Children(func() {
		ui.Text(label).Style(body, s.Width(72))
		ui.StepSlider(value, low, high, 1).Label("悬浮球" + label).Style(s.Grow(1)).OnChange(change)
		ui.Text(func() string { return strconv.Itoa(int(value.Get())) + unit }).
			Style(s.Width(56), s.TextAlign(s.End), s.TextColor(muted))
	})
}
