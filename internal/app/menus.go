package app

import (
	"context"
	"fmt"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/platform"
	"github.com/streamsteel/File-Favorites/internal/store"

	"github.com/egoist/mygo/ui"
)

var sortNames = []string{"自定义顺序", "名称", "添加时间", "类型"}

func (a *App) sortMenu(m *ui.Menu) {
	for i, name := range sortNames {
		order := model.Sort(i)
		m.Item(name).Radio(a.order.Peek() == order).OnClick(func() {
			// A sorting hint is obsolete as soon as the user changes modes.
			ui.Current().CloseToast("")
			a.order.Set(order)
			a.selected.Set("")
		})
	}
}

func (a *App) blankMenu(m *ui.Menu) {
	a.addMenu(m)
	m.Separator()
	m.Item("新建分组").OnClick(a.newGroup)
}

func (a *App) groupMenu(m *ui.Menu, id string) {
	m.Item("重命名分组").OnClick(func() {
		a.groupEditor.Set(&model.Group{ID: id, Name: a.data.Peek().config.GroupName(id)})
	})
	m.Item("删除分组").Danger().OnClick(func() { a.deleteGroup(id) })
}

func (a *App) itemMenu(m *ui.Menu, it model.Item) {
	m.Item("打开").OnClick(func() { a.open(it) })
	m.Item(platform.RevealLabel()).OnClick(func() { a.reveal(it) })
	m.Item("复制绝对路径").OnClick(func() { a.copyPath(it) })
	m.Separator()
	m.Item("编辑收藏").OnClick(func() { a.editor.Set(&it) })
	m.Submenu("移动到分组", func(sub *ui.Menu) {
		add := func(id, name string) {
			sub.Item(name).Radio(id == it.GroupID).Disabled(id == it.GroupID).OnClick(func() { a.moveTo(it.ID, id) })
		}
		add(model.Ungrouped, "未分组")
		for _, g := range a.data.Peek().config.Groups {
			add(g.ID, g.Name)
		}
	})
	if a.data.Peek().unavailable[it.ID] != "" {
		m.Item("重新定位…").OnClick(func() { a.chooseLocation(it) })
	}
	m.Separator()
	m.Item("从收藏中移除").Danger().OnClick(func() { a.confirmRemove(it) })
}

func (a *App) configMenu(m *ui.Menu) {
	m.Item("导入配置").OnClick(func() {
		a.pick(platform.Picker{Title: "导入配置", JSON: true}, func(paths []string) {
			a.importFile(paths[0])
		})
	})
	m.Item("导出配置").OnClick(a.exportFile)
}

func (a *App) exportFile() {
	system := a.system
	run(a, func(context.Context) (string, error) { return system.SaveAs() }, func(path string) {
		if path == "" {
			return
		}
		c := a.data.Peek().config
		settingsPath := a.settingsPath
		a.saving = true
		run(a, func(context.Context) (string, error) {
			if samePath(path, settingsPath) {
				return "", fmt.Errorf("不能覆盖当前设置文件，请另选位置")
			}
			if err := store.Export(path, c); err != nil {
				return "", fmt.Errorf("导出配置失败，请检查导出位置：%w", err)
			}
			return path, nil
		}, func(saved string) {
			ui.Current().Toast("已导出配置到 " + saved)
		})
	})
}

func (a *App) importFile(path string) {
	run(a, func(context.Context) (model.Config, error) {
		return store.Import(path, model.Empty(), store.Replace)
	}, func(incoming model.Config) {
		a.ask(&question{
			title:  "导入配置",
			detail: fmt.Sprintf("文件中有 %d 个分组和 %d 条收藏。合并时相同路径保留现有收藏，替换会清空当前列表。", len(incoming.Groups), len(incoming.Items)),
			ok:     "合并",
			accept: func() { a.applyImport(incoming, store.Merge) },
			extra:  "替换…",
			alternate: func() {
				a.ask(&question{
					title:  "确认替换全部收藏？",
					detail: "当前分组和收藏将被导入内容覆盖。此操作无法撤销，磁盘上的源文件会保留。",
					ok:     "确认替换",
					accept: func() { a.applyImport(incoming, store.Replace) },
				})
			},
		})
	})
}

// Apply exactly the snapshot the user approved, even if the file changed.
func (a *App) applyImport(incoming model.Config, mode store.Mode) {
	current := a.data.Peek().config
	run(a, func(ctx context.Context) (*catalog, error) {
		next := incoming
		if mode == store.Merge {
			next = current.Merge(incoming)
		}
		return inspect(ctx, next), nil
	}, func(next *catalog) {
		a.save(next, func() {
			a.chooseGroup(model.All)
			a.order.Set(model.Custom)
			ui.Current().Toast(fmt.Sprintf("导入成功，现有 %d 条收藏", len(next.config.Items)))
		})
	})
}
