package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/platform"

	"github.com/egoist/mygo/ui"
)

type openResult struct {
	missing, confirm bool
}

func (a *App) open(it model.Item) { a.tryOpen(it, false) }

func (a *App) tryOpen(it model.Item, confirmed bool) {
	system := a.system
	run(a, func(context.Context) (openResult, error) {
		return openTarget(system, it, confirmed)
	}, func(result openResult) {
		a.markMissing(it.ID, result.missing)
		switch {
		case result.missing:
			a.ask(&question{title: "文件不存在", detail: "原路径已失效，请重新定位或移除这条收藏。\n" + it.Path,
				ok: "重新定位…", accept: func() { a.chooseLocation(it) },
				extra: "从收藏中移除", alternate: func() { a.confirmRemove(it) }})
		case result.confirm:
			a.confirmProgram(it)
		}
	})
}

func (a *App) markMissing(id string, missing bool) {
	d := a.data.Peek()
	if missing && d.unavailable[id] == "文件不存在" || !missing && d.unavailable[id] == "" {
		return
	}
	invalid := maps.Clone(d.unavailable)
	if invalid == nil {
		invalid = make(map[string]string)
	}
	if missing {
		invalid[id] = "文件不存在"
	} else {
		delete(invalid, id)
	}
	a.data.Set(snapshot(d.config, invalid))
}

func (a *App) chooseLocation(it model.Item) {
	pick := func(directory bool) {
		a.pick(platform.Picker{Title: "重新定位", Directory: directory}, func(paths []string) {
			path := paths[0]
			run(a, func(context.Context) (model.File, error) { return checkFile(path) }, func(f model.File) {
				old := a.data.Peek()
				c := old.config.Clone()
				if err := c.Relocate(it.ID, f); err != nil {
					a.issue.Set(err.Error())
					return
				}
				invalid := maps.Clone(old.unavailable)
				delete(invalid, it.ID)
				a.save(snapshot(c, invalid), func() {
					a.focusItem(it.ID)
					ui.Current().Toast("已更新收藏路径")
				})
			})
		})
	}
	a.ask(&question{title: "重新定位", detail: "选择「" + it.Name + "」现在的位置。只会更新收藏路径。",
		ok: "选择文件", accept: func() { pick(false) }, extra: "选择文件夹", alternate: func() { pick(true) }})
}

func (a *App) reveal(it model.Item) {
	system := a.system
	run(a, func(context.Context) (struct{}, error) {
		if err := system.Reveal(it.Path); err != nil {
			return struct{}{}, fmt.Errorf("无法定位「%s」，请检查路径和权限：%w", it.Name, err)
		}
		return struct{}{}, nil
	}, func(struct{}) {})
}

func (a *App) copyPath(it model.Item) {
	system := a.system
	run(a, func(context.Context) (string, error) {
		if err := system.Copy(it.Path); err != nil {
			return "", fmt.Errorf("复制路径失败，请检查剪贴板：%w", err)
		}
		return "已复制绝对路径", nil
	}, func(message string) { ui.Current().Toast(message) })
}

func (a *App) confirmRemove(it model.Item) {
	a.ask(&question{title: "移除收藏？", detail: "将从收藏夹中移除「" + it.Name + "」，磁盘上的文件会保留。", ok: "确认移除", accept: func() {
		d := a.data.Peek()
		c := d.config.Clone()
		if err := c.Remove(it.ID); err != nil {
			a.issue.Set(err.Error())
			return
		}
		invalid := maps.Clone(d.unavailable)
		delete(invalid, it.ID)
		a.save(snapshot(c, invalid), func() {
			if a.selected.Peek() == it.ID {
				a.selected.Set("")
			}
			ui.Current().Toast("已移除收藏")
		})
	}})
}

func openTarget(system platform.Desktop, it model.Item, confirmed bool) (openResult, error) {
	executable, err := platform.CheckOpen(it.Path)
	if errors.Is(err, os.ErrNotExist) {
		return openResult{missing: true}, nil
	}
	if err != nil {
		return openResult{}, fmt.Errorf("无法打开，请检查文件权限：%w", err)
	}
	if executable && !confirmed {
		return openResult{confirm: true}, nil
	}
	if err := system.Open(it.Path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return openResult{missing: true}, nil
		}
		return openResult{}, fmt.Errorf("打开「%s」失败，请检查默认应用和访问权限：%w", it.Name, err)
	}
	return openResult{}, nil
}

func (a *App) confirmProgram(it model.Item) {
	a.ask(&question{title: "确认运行程序？", detail: "将运行以下程序或脚本，请确认来源可信。\n" + it.Path,
		ok: "确认运行", accept: func() { a.tryOpen(it, true) }})
}

// Only the main window may offer repairs or executable confirmation.
func (a *App) openFromPanel(it model.Item, notify func(string), hide func()) {
	data := a.data.Peek()
	current, ok := data.config.Item(it.ID)
	if !ok || current.Path != it.Path {
		notify("收藏已变更，请重新选择。")
		return
	}
	if reason := data.unavailable[it.ID]; reason != "" {
		notify(reason + "，请到主界面刷新或重新定位。")
		return
	}
	if a.busy.Peek() || a.question.Peek() != nil {
		notify("请先完成主界面操作。")
		return
	}
	system := a.system
	type outcome struct {
		openResult
		err error
	}
	run(a, func(context.Context) (outcome, error) {
		result, err := openTarget(system, current, false)
		return outcome{result, err}, nil
	}, func(out outcome) {
		switch {
		case out.err != nil:
			notify(out.err.Error())
		case out.missing:
			a.markMissing(it.ID, true)
			notify("文件不存在，请到主界面重新定位。")
		case out.confirm:
			hide()
			a.ShowMain()
			a.confirmProgram(current)
		default:
			hide()
		}
	})
}
