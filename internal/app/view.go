package app

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/streamsteel/File-Favorites/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) layout() {
	ui.Row().Style(stretch, s.Align(s.Stretch), s.Background(surface), s.TextColor(ink)).Children(func() {
		a.sidebar()
		ui.Column().Style(s.Grow(1), s.Width(0), s.Padding(24, 24, 0), s.Gap(16)).Children(func() {
			a.topbar()
			a.gridArea()
		})
	})
}

func (a *App) sidebar() {
	size := ui.Current().Size()
	ui.Column().Style(s.Width(func() float32 {
		if size.Get().Width < 940 {
			return 208
		}
		return 248
	}), s.Background(drawer), s.Padding(24, 16, 16), s.Gap(8)).Children(func() {
		ui.Row().Style(row, s.Padding(0, 8, 16), s.Gap(8)).Children(func() {
			ui.Image(brand).Style(s.Width(36), s.Height(36))
			ui.Text("File Favorites").Style(s.FontSize(func() float32 {
				if size.Get().Width < 940 {
					return 16
				}
				return 18
			}), s.FontWeight(s.Semibold), s.SingleLine(true))
		})
		a.navItem(model.All, "全部收藏", allIcon)
		a.navItem(model.Ungrouped, "未分组", trayIcon)
		ui.Box().Style(s.Padding(8, 12)).Children(func() {
			ui.Box().Style(s.Height(1), s.Background(outline))
		})
		ui.Text("我的分组").Style(s.Padding(0, 16, 4), s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(muted))
		ui.ScrollView().Style(s.Grow(1), s.Height(0), s.Gap(4)).Children(func() {
			ui.For(func() []model.Group { return a.data.Get().config.Groups }, func(g model.Group) string { return g.ID }, func(g model.Group) {
				a.navItem(g.ID, g.Name, groupIcon)
			})
		})
		ui.Button("").Label("新建分组").Style(rounded, s.Height(48), s.Radius(24), s.TextColor(primary), s.Background(surface), s.Gap(8)).Disabled(a.busy).OnClick(a.newGroup).Children(func() {
			icon(newGroupIcon, 20)
			ui.Text("新建分组")
		})
		a.settingsButton()
	})
}

func (a *App) navItem(id, name string, glyph *ui.SVG) {
	over := ui.NewSignal(false)
	selected := func() bool { return a.group.Get() == id }
	el := ui.Button("").Label(name).OnFileDragOver(over.Set).OnFileDrop(func(paths []string) { a.add(paths, id) }).Style(flat, s.Height(56), s.Radius(28), s.Padding(0, 16), s.Gap(12), s.TextColor(muted),
		s.When(selected, s.Background(secondary), s.TextColor(onSecondary), s.FontWeight(s.Semibold), s.Hover(s.Background(pressed))),
	).OnClick(func() { a.chooseGroup(id) }).Style(s.When(over, s.Background(secondary), s.BorderWidth(2), s.BorderColor(primary))).Children(func() {
		icon(glyph, 21)
		ui.Text(func() string {
			if over.Get() {
				return "松开添加到" + a.targetName(id)
			}
			return name
		}).Style(s.SingleLine(true), s.Grow(1), s.Width(0), s.FontSize(14)).TooltipTruncated()
		ui.Text(func() string { return strconv.Itoa(a.data.Get().counts[id]) }).Style(s.FontSize(13))
	})
	a.groupActions(el, id, over)
	ui.Watch(selected, func(on, prev bool) {
		if on {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
}

func circle(label string, glyph *ui.SVG) ui.Element {
	return ui.Button("").Label(label).Tooltip(label).Style(flat, s.Width(40), s.Height(40), s.Padding(0), s.Radius(20), s.TextColor(muted)).Children(func() { icon(glyph, 21) })
}

func (a *App) topbar() {
	ui.Row().Style(row).Children(func() {
		ui.Text(func() string { return a.data.Get().config.GroupName(a.group.Get()) }).Style(s.FontSize(26), s.FontWeight(s.Semibold), s.SingleLine(true), s.Shrink(1)).TooltipTruncated()
		ui.Text(a.countLabel).Style(caption, s.NoShrink(true), s.Background(quiet), s.Padding(4, 10), s.Radius(12))
		ui.Box().Style(s.Grow(1))
		circle("刷新", refreshIcon).Disabled(a.busy).OnClick(a.refresh)
		circle("配置管理", menuIcon).Disabled(a.busy).Menu(a.configMenu)
		ui.PrimaryButton("").Label("添加").Style(rounded, s.Background(primary), s.TextColor(onPrimary), s.Padding(0, 16), s.Gap(6)).Disabled(a.busy).Menu(a.addMenu).Children(func() {
			icon(plusIcon, 19)
			ui.Text("添加")
			icon(downIcon, 16)
		})
	})
	ui.Row().Style(row, s.Gap(16)).Children(func() {
		ui.SearchField(a.query).Label("搜索收藏").Placeholder("搜索名称、路径或备注").Style(s.Grow(1), s.Width(0), s.Height(44), s.Radius(22), s.Background(quiet), s.BorderWidth(0), s.FontSize(14))
		ui.Button("").Label("排序方式").Style(rounded, s.Height(44), s.Radius(22), s.Padding(0, 16), s.Gap(8), s.Background(surface)).Menu(a.sortMenu).Children(func() {
			icon(sortIcon, 19)
			ui.Text(func() string { return sortNames[a.order.Get()] })
			icon(downIcon, 16)
		})
	})
}

func (a *App) collection() {
	empty := func() bool { return len(a.visible.Get()) == 0 }
	a.grid = ui.GridView(a.visible, func(it model.Item) string { return it.ID }, a.card).
		CellSize(148, 160).Select(a.selected).OnActivate(a.open).ItemLabel(func(it model.Item) string { return it.Name }).
		Label("收藏网格").Style(s.Grow(1), s.Gap(16), s.Padding(8, 0, 24))
	a.grid.Hidden(empty).OnKey(a.gridKey).OnDrop(func(from draggedItem, _ ui.Point) { a.reorder(string(from), "") })
	ui.Show(empty, func() {
		ui.Column().Style(s.Grow(1), center, s.Gap(12), s.PaddingBottom(56)).Children(func() {
			ui.Image(emptyArt).Style(s.Width(192), s.Height(138))
			ui.Show(func() bool { return strings.TrimSpace(a.query.Get()) != "" }, func() {
				ui.Text("没有匹配的收藏").Style(dialogTitle)
				ui.Text("请换个关键词，或点击右上角「添加」新收藏").Style(s.TextColor(muted))
				ui.Button("清空搜索").Style(rounded).OnClick(func() { a.query.Set("") })
			}, func() {
				ui.Text("还没有收藏").Style(dialogTitle)
				ui.Text("把文件或文件夹拖到这里，或点击右上角「添加」").Style(s.TextColor(muted))
			})
		})
	})
}

func (a *App) card(it model.Item, r ui.ListRow) {
	invalid := ui.NewMemo(func() string { return a.data.Get().unavailable[it.ID] })
	missing := func() bool { return invalid.Get() != "" }
	r.Element().Style(s.Padding(12), s.Radius(20), s.Gap(8), s.TextColor(ink),
		s.Background(tile), s.BorderWidth(1), s.BorderColor(outline),
		s.Hover(s.Background(hover), s.BorderColor(secondary)), s.Pressed(s.Background(pressed)),
		s.When(r.Selected, s.Background(secondary), s.BorderColor(primary), s.TextColor(onSecondary)),
		s.When(missing, s.TextColor(muted))).Tooltip(it.Path)
	a.cardActions(r.Element(), it)
	ui.Dynamic(func() { fileIcon(it, missing()) })
	ui.Text(it.Name).Style(s.Width(s.Fill), s.FontSize(14), s.FontWeight(s.Medium), s.SingleLine(true), s.TextAlign(s.Center))
	ui.Show(missing, func() {
		ui.Text(invalid.Get).Style(caption, s.Background(quiet), s.Padding(2, 8), s.Radius(8))
	}, func() {
		ui.Text(filepath.Base(filepath.Dir(it.Path))).Style(caption, s.Width(s.Fill), s.TextAlign(s.Center))
	})
}
