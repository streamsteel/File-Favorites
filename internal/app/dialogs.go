package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/streamsteel/File-Favorites/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type question struct {
	title, detail, ok, extra string
	accept, alternate        func()
}

func (a *App) ask(q *question) { a.question.Set(q) }

func (a *App) dialogs() {
	a.pasteDialog()
	ui.DialogFor(a.question, func(q *question, panel ui.Element) {
		panel.Label(q.title).Style(dialogStyle, s.Width(488))
		ui.Text(q.title).Style(dialogTitle)
		detail(q.detail)
		choose := func(fn func()) func() {
			return func() {
				a.question.Set(nil)
				fn()
			}
		}
		ui.Row().Style(row, s.Justify(s.End)).Children(func() {
			// Keep Enter and keyboard repeats on the safe default.
			ui.Button("取消").Style(rounded, flat).OnClick(func() { a.question.Set(nil) }).Focus()
			if q.alternate != nil {
				ui.Button(q.extra).Style(rounded).OnClick(choose(q.alternate))
			}
			ui.PrimaryButton(q.ok).Style(rounded).OnClick(choose(q.accept))
		})
	})
	ui.DialogFor(a.groupEditor, a.editGroup)
	ui.DialogFor(a.editor, a.editItem)
}

func detail(text string) {
	ui.ScrollView().Style(s.MaxHeight(216)).Children(func() { ui.Text(text).Style(body) })
}

func (a *App) update(change func(*model.Config) error, done func()) {
	d := a.data.Peek()
	c := d.config.Clone()
	if err := change(&c); err != nil {
		a.issue.Set(err.Error())
		return
	}
	a.save(snapshot(c, d.unavailable), done)
}

func (a *App) newGroup() { a.groupEditor.Set(&model.Group{}) }

func (a *App) editGroup(g *model.Group, panel ui.Element) {
	title := "新建分组"
	if g.ID != "" {
		title = "重命名分组"
	}
	panel.Label(title).Style(dialogStyle)
	name := ui.NewSignal(g.Name)
	cancel := func() { a.groupEditor.Set(nil) }
	submit := func() {
		if a.busy.Peek() {
			return
		}
		var id string
		a.update(func(c *model.Config) error {
			var err error
			id, err = c.SaveGroup(g.ID, name.Peek())
			return err
		}, func() {
			cancel()
			if g.ID == "" {
				a.chooseGroup(id)
			}
		})
	}
	ui.Text(title).Style(dialogTitle)
	ui.TextInput(name).Placeholder("输入分组名称").OnSubmit(submit).Label("分组名称").Style(fieldStyle).Focus()
	a.actions("保存分组", cancel, submit)
}

func (a *App) deleteGroup(id string) {
	d := a.data.Peek()
	a.ask(&question{
		title:  "删除分组？",
		detail: fmt.Sprintf("删除「%s」后，里面的 %d 条收藏会移入「未分组」。磁盘上的文件会保留。", d.config.GroupName(id), d.counts[id]),
		ok:     "删除分组",
		accept: func() {
			a.update(func(c *model.Config) error { return c.DeleteGroup(id) }, func() {
				if a.group.Peek() == id {
					a.chooseGroup(model.Ungrouped)
				}
				ui.Current().Toast("分组已删除，收藏已保留")
			})
		},
	})
}

func (a *App) editItem(it *model.Item, panel ui.Element) {
	panel.Label("编辑收藏").Style(dialogStyle, s.Width(504), s.Gap(12), s.Padding(20, 24))
	c := a.data.Peek().config
	name, note := ui.NewSignal(it.Name), ui.NewSignal(it.Note)
	group := ui.NewSignal(it.GroupID)
	groups := []string{model.Ungrouped}
	for _, g := range c.Groups {
		groups = append(groups, g.ID)
	}
	position := ui.NewSignal("")
	ui.Watch(group.Get, func(id, prev string) {
		pos := a.data.Peek().counts[id] + 1
		if id == it.GroupID {
			pos = c.Position(it.ID)
		}
		position.Set(strconv.Itoa(pos))
	})
	cancel := func() { a.editor.Set(nil) }
	submit := func() {
		n, err := strconv.Atoi(strings.TrimSpace(position.Peek()))
		if err != nil || n < 1 {
			a.issue.Set("组内位置请输入从 1 开始的整数。")
			return
		}
		a.update(func(c *model.Config) error {
			return c.Edit(it.ID, name.Peek(), note.Peek(), group.Peek(), n)
		}, func() {
			cancel()
			a.focusItem(it.ID)
			ui.Current().Toast("收藏已更新")
		})
	}
	ui.Text("编辑收藏").Style(dialogTitle)
	field("显示名", func() { ui.TextInput(name).Label("显示名").Style(fieldStyle).Focus() })
	field("绝对路径（只读）", func() {
		ui.TextInput(ui.NewSignal(it.Path)).ReadOnly(true).Label("收藏路径").Style(fieldStyle, s.TextColor(muted)).Tooltip(it.Path)
	})
	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Width(0)).Children(func() {
			field("所属分组", func() { ui.SelectNamed(group, groups, c.GroupName).Label("选择分组").Style(fieldStyle) })
		})
		ui.Column().Style(s.Width(120)).Children(func() {
			field("组内位置", func() { ui.TextInput(position).Label("组内位置").Style(fieldStyle) })
		})
	})
	field("备注", func() {
		ui.TextArea(note).Placeholder("可选").Label("备注").Style(fieldStyle, s.MinHeight(48), s.Height(64))
	})
	a.actions("保存修改", cancel, submit)
}

func field(label string, control func()) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(label).Style(caption)
		control()
	})
}
