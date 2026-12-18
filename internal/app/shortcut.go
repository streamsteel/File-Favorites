package app

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type shortcutRegistry interface {
	Register(string, func()) error
	Unregister(string)
}

type hotkey struct {
	registry  shortcutRegistry
	active    string
	toggle    func()
	recording bool
}

func (k *hotkey) release() {
	if k.active != "" {
		k.registry.Unregister(k.active)
		k.active = ""
	}
}

// Keep the current binding until the replacement is accepted. Canonicalize
// aliases so a restored CmdOrCtrl shortcut cannot conflict with itself.
func (k *hotkey) bind(value string) error {
	key, err := ui.ParseKeyShortcut(value)
	if err != nil {
		return fmt.Errorf("无法识别快捷键 %q：%w", value, err)
	}
	if key.IsZero() {
		k.release()
		return nil
	}
	if key.Mods & ^ui.Shift == 0 && (key.Key < ui.KeyF1 || key.Key > ui.KeyF12) {
		return fmt.Errorf("快捷键 %s 缺少修饰键", key.String())
	}
	next := key.Accelerator()
	if next == k.active {
		return nil
	}
	if err := k.registry.Register(next, k.toggle); err != nil {
		return fmt.Errorf("无法注册 %s，可能已被占用：%w", key.String(), err)
	}
	k.release()
	k.active = next
	return nil
}

func (a *App) bindShortcut(value string) bool {
	if a.keys == nil {
		return true
	}
	if err := a.keys.bind(value); err != nil {
		a.shortcutIssue.Set("请换一个组合键或禁用快捷键。" + err.Error())
		return false
	}
	a.shortcutIssue.Set("")
	return true
}

func (a *App) recordingShortcut(on bool) {
	k := a.keys
	if k == nil || on == k.recording {
		return
	}
	k.recording = on
	if on {
		k.release()
		return
	}
	if k.active == "" {
		// A failed replacement must leave the old shortcut usable and
		// keep the registration error visible.
		if err := k.bind(a.prefs.Peek().Shortcut); err != nil {
			a.shortcutIssue.Set("请换一个组合键或禁用快捷键。" + err.Error())
		}
	}
}

func (a *App) startShortcut() {
	a.keys = &hotkey{registry: mygo.GlobalShortcut, toggle: a.ball.togglePanel}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.keys.release() })
}

func (b *ball) togglePanel() {
	if b.down || b.panel == nil {
		return
	}
	b.stopLeave()
	b.stopOpen()
	if b.panel.active {
		b.panel.hide()
		return
	}
	if !b.config.Enabled {
		b.locate(b.config)
	}
	b.panel.show()
}
