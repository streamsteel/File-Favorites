package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/settings"
	"github.com/streamsteel/File-Favorites/internal/store"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type preferences struct {
	shortcutIssue   *ui.Signal[string]
	prefs           *ui.Signal[settings.Config]
	settingsOpen    *ui.Signal[bool]
	loaded, writing bool
	settingsPath    string
	saved           settings.Config
}

func newPreferences() preferences {
	return preferences{shortcutIssue: ui.NewSignal(""), prefs: ui.NewSignal(settings.Default()), settingsOpen: ui.NewSignal(false)}
}

type loadedSettings struct {
	path, warning string
	value         settings.Config
}

func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if strings.EqualFold(model.PathKey(a), model.PathKey(b)) {
		return true
	}
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}

func loadPreferences(dst string, err error, c model.Config) loadedSettings {
	p := loadedSettings{value: settings.Default()}
	if err != nil {
		p.warning = err.Error()
		return p
	}
	for _, it := range c.Items {
		if samePath(dst, it.Path) {
			p.warning = "设置文件与收藏的源文件重合，已暂停设置写入。请更换配置目录。"
			return p
		}
	}
	value, backup, err := store.LoadSettings(dst)
	if err != nil {
		p.warning = err.Error()
		return p
	}
	p.path, p.value = dst, value
	if backup != "" {
		p.warning = "设置已损坏，已恢复默认设置。原文件备份在：\n" + backup
	}
	return p
}

func (a *App) initPreferences(p loadedSettings) {
	a.loaded = true
	a.settingsPath = p.path
	p.value.Login = mygo.App.OpenAtLogin()
	a.saved = p.value
	a.applyPreferences(p.value)
	if !a.bindShortcut(p.value.Shortcut) {
		a.alert(a.shortcutIssue.Peek())
	}
	if p.warning != "" {
		a.alert(p.warning)
	}
}

func (a *App) applyPreferences(p settings.Config) {
	previous := a.prefs.Peek()
	a.prefs.Set(p)
	if a.ball != nil {
		a.ball.configure(p)
	}
	if previous.Theme == p.Theme {
		return
	}
	source := mygo.ThemeSystem
	switch p.Theme {
	case "dark":
		source = mygo.ThemeDark
	case "light":
		source = mygo.ThemeLight
	}
	mygo.Theme.SetSource(source)
}

func (a *App) changeSettings(next settings.Config) {
	old := a.prefs.Peek()
	if next == old {
		if a.shortcutIssue.Peek() != "" {
			a.bindShortcut(next.Shortcut)
		}
		return
	}
	if a.settingsPath == "" {
		a.alert("设置未保存。请等待配置加载完成，或检查配置目录权限后重启。")
		return
	}
	if next.Shortcut != old.Shortcut && !a.bindShortcut(next.Shortcut) {
		return
	}
	if next.Login != old.Login {
		err := mygo.App.SetOpenAtLogin(next.Login)
		if err != nil || mygo.App.OpenAtLogin() != next.Login {
			msg := "未能更改开机启动。请使用打包版并检查系统登录项权限。"
			if err != nil {
				msg += "\n" + err.Error()
			}
			a.alert(msg)
			return
		}
	}
	a.applyPreferences(next)
	a.flushSettings()
}

// Only one snapshot can be in flight. Rapid slider samples replace the
// pending snapshot, never a newer value with an older completion.
func (a *App) flushSettings() {
	p := a.prefs.Peek()
	if a.writing || p == a.saved {
		return
	}
	a.writing = true
	host, ctx, path := a.host, a.ctx, a.settingsPath
	go func() {
		err := store.SaveSettings(path, p)
		if ctx.Err() != nil {
			return
		}
		host.Post(func() {
			if ctx.Err() != nil {
				return
			}
			a.writing = false
			if err != nil {
				if a.prefs.Peek().Login != a.saved.Login {
					if undo := mygo.App.SetOpenAtLogin(a.saved.Login); undo != nil {
						a.saved.Login = mygo.App.OpenAtLogin()
						a.alert("无法还原系统登录项，请检查系统设置。" + undo.Error())
					}
				}
				if a.prefs.Peek().Shortcut != a.saved.Shortcut && !a.bindShortcut(a.saved.Shortcut) {
					a.keys.release()
					a.alert(a.shortcutIssue.Peek())
				}
				a.applyPreferences(a.saved)
				a.alert(fmt.Sprintf("设置未保存，请检查目录权限和磁盘空间。\n%v", err))
				a.afterWrite(false)
				return
			}
			a.saved = p
			a.flushSettings()
			a.afterWrite(true)
		})
	}()
}
