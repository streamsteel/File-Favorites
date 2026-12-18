package app

import (
	"slices"

	"github.com/streamsteel/File-Favorites/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Distinct drag types keep group sorting independent of card movement.
type draggedItem string
type draggedGroup string

func (a *App) groupActions(el ui.Element, id string, over *ui.Signal[bool]) {
	if id == model.All {
		return
	}
	el.OnDrop(func(source draggedItem, _ ui.Point) { a.moveTo(string(source), id) }).
		OnDragOver(func(_ draggedItem, in bool) { over.Set(in) })
	if id == model.Ungrouped {
		return
	}
	target := ui.NewSignal(false)
	el.ContextMenu(func(m *ui.Menu) { a.groupMenu(m, id) }).
		Drag(draggedGroup(id)).
		OnDrop(func(from draggedGroup, _ ui.Point) {
			if string(from) != id {
				a.update(func(c *model.Config) error { return c.MoveGroup(string(from), id) }, nil)
			}
		}).
		OnDragOver(func(from draggedGroup, in bool) { target.Set(in && string(from) != id) }).
		Style(s.When(target, s.Background(secondary), s.BorderColor(primary), s.BorderWidth(2)))
}

func (a *App) moveTo(id, group string) {
	it, ok := a.data.Peek().config.Item(id)
	if !ok || it.GroupID == group {
		return
	}
	a.update(func(c *model.Config) error { return c.Edit(id, it.Name, it.Note, group, 0) }, func() {
		a.chooseGroup(group)
		a.focusItem(id)
		ui.Current().Toast("已移入「" + a.data.Peek().config.GroupName(group) + "」")
	})
}

func (a *App) cardActions(el ui.Element, it model.Item) {
	target := ui.NewSignal(false)
	el.ContextMenu(func(m *ui.Menu) { a.itemMenu(m, it) }).
		Drag(draggedItem(it.ID)).
		OnDragging(func(start bool) {
			if start {
				// Messages overlay the last row and would intercept a drop.
				ui.Current().CloseToast("")
			}
		}).
		OnDrop(func(from draggedItem, _ ui.Point) { a.reorder(string(from), it.ID) }).
		OnDragOver(func(from draggedItem, in bool) { target.Set(in && string(from) != it.ID) }).
		Style(s.When(target, s.Background(secondary), s.BorderColor(primary), s.BorderWidth(2)))
}

// Dragging onto another card puts the source in that card's position.
// An empty target denotes the unoccupied portion at the end of the grid.
func (a *App) reorder(from, to string) {
	if from == to {
		return
	}
	if a.order.Peek() != model.Custom {
		ui.Current().Toast("请先切换到「自定义顺序」再拖动排序")
		return
	}
	items := a.visible.Peek()
	index := func(id string) int { return slices.IndexFunc(items, func(it model.Item) bool { return it.ID == id }) }
	src, dst := index(from), index(to)
	if src < 0 || len(items) < 2 {
		return
	}
	if to == "" {
		dst = len(items) - 1
	}
	if dst < 0 || dst == src {
		return
	}
	if src < dst {
		dst++
	}
	reordered := ui.MoveItems(items, []int{src}, dst)
	a.update(func(c *model.Config) error { return c.Reorder(reordered) }, func() {
		a.selected.Set(from)
	})
}

func (a *App) gridKey(k ui.KeyEvent) bool {
	if k.Mods != 0 || (k.Key != ui.KeyDelete && k.Key != ui.KeyBackspace) {
		return false
	}
	for _, it := range a.visible.Peek() {
		if it.ID == a.selected.Peek() {
			a.confirmRemove(it)
			return true
		}
	}
	return false
}
