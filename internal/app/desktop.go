package app

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type desktop struct {
	keys          *hotkey
	ball          *ball
	main          *mygo.Window
	tray          *mygo.Tray
	showRequested bool
	quitPending   bool
	host          *ui.Context
}

// Start owns the windows for the lifetime of the application. Closing a
// resident main window hides it so the same view and catalog stay mounted.
func (a *App) Start() {
	background := mygo.App.WasOpenedAtLogin() && !a.showRequested
	if background {
		mygo.App.Dock.Hide()
	}
	a.main = mygo.NewWindow(mygo.WindowOptions{
		Title: "File Favorites", Width: 1120, Height: 736, MinWidth: 800, MinHeight: 520,
		Content: ui.View(a.View), Hidden: background,
	})
	a.startBall()
	a.ball.startPanel()
	a.startShortcut()
	var err error
	a.tray, err = newTray(a.ShowMain, func() {
		a.main.Update(func() {
			p := a.prefs.Peek()
			p.Enabled = !p.Enabled
			a.changeSettings(p)
		})
	}, func() {
		a.ShowMain()
		a.main.Update(func() { a.settingsOpen.Set(true) })
	}, mygo.App.Quit, func() bool { return a.prefs.Peek().Enabled })
	if err != nil {
		a.ShowMain()
		a.alert(fmt.Sprintf("无法创建托盘图标，关闭窗口将退出应用。请重启后重试。\n%v", err))
	}
	a.main.OnClose(func(e *mygo.CloseEvent) {
		if e.Quitting {
			return
		}
		e.PreventDefault()
		if a.prefs.Peek().CloseToTray && a.tray != nil {
			a.main.Hide()
			mygo.App.Dock.Hide()
			return
		}
		a.host.Post(mygo.App.Quit)
	})
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if !e.SessionEnding && a.Saving() {
			e.PreventDefault()
			a.quitPending = true
		}
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	mygo.App.OnActivate(func(bool) {
		if !a.main.IsVisible() {
			a.ShowMain()
		}
	})
}

func (a *App) ShowMain() {
	a.showRequested = true
	if a.main == nil {
		return
	}
	if mygo.App.ActivationPolicy() == mygo.ActivationPolicyAccessory {
		mygo.App.Dock.Show()
	}
	if a.main.IsMinimized() {
		a.main.Restore()
	}
	a.main.Show()
	a.main.Focus()
}

func (a *App) afterWrite(ok bool) {
	if !ok {
		if a.main != nil && !a.main.IsVisible() {
			a.ShowMain()
		}
		a.quitPending = false
	}
	if a.quitPending && !a.Saving() {
		a.quitPending = false
		a.host.Post(mygo.App.Quit)
	}
}

func (a *App) alert(msg string) {
	if old := a.issue.Peek(); old != "" {
		msg = old + "\n" + msg
	}
	a.issue.Set(msg)
}
