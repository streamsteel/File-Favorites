// Package app binds the local catalog to native MyGo windows.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/platform"
	"github.com/streamsteel/File-Favorites/internal/store"

	"github.com/egoist/mygo/ui"
)

type catalog struct {
	config      model.Config
	counts      map[string]int
	unavailable map[string]string
}

func snapshot(c model.Config, unavailable map[string]string) *catalog {
	return &catalog{config: c, counts: c.Counts(), unavailable: unavailable}
}

type App struct {
	preferences
	desktop
	question               *ui.Signal[*question]
	editor                 *ui.Signal[*model.Item]
	groupEditor            *ui.Signal[*model.Group]
	system                 platform.Desktop
	saving                 bool
	pasting                *ui.Signal[bool]
	data                   *ui.Signal[*catalog]
	group, query, selected *ui.Signal[string]
	order                  *ui.Signal[model.Sort]
	visible                *ui.Memo[[]model.Item]
	grid                   *ui.GridElement[model.Item, string]
	issue                  *ui.Signal[string]
	busy                   *ui.Signal[bool]
	ctx                    context.Context
	path                   string
}

func New() *App {
	return &App{
		preferences: newPreferences(),
		system:      platform.Native{},
		data:        ui.NewSignal(snapshot(model.Empty(), nil)),
		group:       ui.NewSignal(model.All),
		query:       ui.NewSignal(""),
		selected:    ui.NewSignal(""),
		order:       ui.NewSignal(model.Custom),
		question:    ui.NewSignal[*question](nil),
		editor:      ui.NewSignal[*model.Item](nil),
		groupEditor: ui.NewSignal[*model.Group](nil),
		pasting:     ui.NewSignal(false),
		issue:       ui.NewSignal(""),
		busy:        ui.NewSignal(false),
	}
}

// Saving reports whether a configuration write still needs to finish.
func (a *App) Saving() bool { return a.saving || a.writing }

func (a *App) View() {
	c := ui.Current()
	a.host = c
	c.SetThemes(lightTheme(), darkTheme())
	c.SetMenuPresentation(ui.PopoverMenus)
	ctx, cancel := context.WithCancel(context.Background())
	a.ctx = ctx
	ui.OnCleanup(cancel)
	a.visible = ui.NewMemoFunc(func() []model.Item {
		return a.data.Get().config.Filter(a.group.Get(), a.query.Get(), a.order.Get())
	}, slices.Equal[[]model.Item])
	a.layout()
	a.dialogs()
	a.settingsDialog()
	ui.DialogFor(a.issue, func(text string, panel ui.Element) {
		panel.Label("提示").Style(dialogStyle)
		ui.Text("提示").Style(dialogTitle)
		detail(text)
		ui.PrimaryButton("知道了").Style(rounded).OnClick(func() { a.issue.Set("") })
	})
	c.Post(a.load)
}

// run serializes operations for this window. A worker sees a snapshot, never
// live signals. Closing the view cancels scans and discards late callbacks.
func run[T any](a *App, work func(context.Context) (T, error), done func(T)) {
	if a.busy.Peek() {
		a.issue.Set("上一步操作还未结束，请稍后重试。")
		return
	}
	host, ctx := ui.Current(), a.ctx
	a.busy.Set(true)
	go func() {
		value, err := work(ctx)
		if ctx.Err() != nil {
			return
		}
		host.Post(func() {
			if ctx.Err() != nil {
				return
			}
			if a.saving {
				defer a.afterWrite(err == nil)
			}
			a.saving = false
			a.busy.Set(false)
			if err != nil {
				a.issue.Set(err.Error())
				return
			}
			done(value)
		})
	}()
}

type initial struct {
	path, backup string
	data         *catalog
}

func (a *App) load() {
	host := a.host
	readPrefs := !a.loaded
	run(a, func(ctx context.Context) (initial, error) {
		path, err := store.Path()
		if err != nil {
			return initial{}, err
		}
		dst, settingsErr := store.SettingsPath(path)
		if errors.Is(settingsErr, store.ErrConfigCollision) {
			return initial{}, settingsErr
		}
		c, backup, err := store.Load(path)
		if err != nil {
			return initial{}, err
		}
		if readPrefs {
			p := loadPreferences(dst, settingsErr, c)
			host.Post(func() {
				if ctx.Err() == nil {
					a.initPreferences(p)
				}
			})
		}
		return initial{path, backup, inspect(ctx, c)}, nil
	}, func(result initial) {
		a.path = result.path
		a.data.Set(result.data)
		if result.backup != "" {
			a.alert("配置文件已损坏，已使用空收藏夹启动。原文件备份在：\n" + result.backup)
		}
	})
}

func inspect(ctx context.Context, c model.Config) *catalog {
	invalid := map[string]string{}
	for i, it := range c.Items {
		if ctx.Err() != nil {
			break
		}
		info, err := os.Stat(it.Path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			invalid[it.ID] = "文件不存在"
		case err != nil:
			invalid[it.ID] = "无法访问"
		default:
			c.Items[i].IsDir = info.IsDir()
		}
	}
	return snapshot(c, invalid)
}

func (a *App) refresh() {
	if a.path == "" {
		a.load()
		return
	}
	c := a.data.Peek().config.Clone()
	run(a, func(ctx context.Context) (*catalog, error) { return inspect(ctx, c), nil }, a.data.Set)
}

func (a *App) chooseGroup(id string) {
	a.group.Set(id)
	a.query.Set("")
	a.selected.Set("")
}

func (a *App) countLabel() string {
	if a.busy.Get() {
		return "处理中…"
	}
	return fmt.Sprintf("%d 项", len(a.visible.Get()))
}
