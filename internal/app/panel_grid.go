package app

import (
	"fmt"
	"strconv"

	"github.com/streamsteel/File-Favorites/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	panelColumns   = 3
	panelPageSize  = panelColumns * 3
	panelPadding   = 10
	sectionGap     = 8
	sectionPadding = 6
	sectionHeader  = 32
	cellHeight     = 68
	cellGap        = 4
)

type panelGrid struct {
	icons iconCache
	pages map[string]int // Zero-based, retained when the panel is hidden.
}

type panelSection struct {
	id, name string
	cells    []panelCell
}

type panelCell struct {
	item    *model.Item
	missing bool
}

// The catalog already has the user's custom order. Split it in one pass,
// independently of the main window's current search, group and sort.
func panelSections(d *catalog) []panelSection {
	groups := make(map[string][]panelCell, len(d.config.Groups)+1)
	for i := range d.config.Items {
		it := &d.config.Items[i]
		groups[it.GroupID] = append(groups[it.GroupID], panelCell{it, d.unavailable[it.ID] != ""})
	}
	var sections []panelSection
	add := func(id, name string) {
		if cells := groups[id]; len(cells) != 0 {
			sections = append(sections, panelSection{id, name, cells})
		}
	}
	add(model.Ungrouped, "未分组")
	for _, group := range d.config.Groups {
		add(group.ID, group.Name)
	}
	return sections
}

// Keep the next group's heading in place when the last page is shorter.
func sectionHeight(count int) int {
	rows := (min(count, panelPageSize) + panelColumns - 1) / panelColumns
	return 2*sectionPadding + sectionHeader + rows*cellHeight + (rows-1)*cellGap
}

func panelHeight(d *catalog) int {
	height := 2*(panelPadding+1) - sectionGap // Include the panel's one-DIP border.
	for id, count := range d.counts {
		if id != model.All && count > 0 {
			height += sectionGap + sectionHeight(count)
		}
	}
	return min(460, max(130, height))
}

func (g *panelGrid) view(a *App, open func(model.Item)) {
	if g.pages == nil {
		g.pages = make(map[string]int)
	}
	ui.Watch(a.data.Get, func(d, _ *catalog) {
		for id, page := range g.pages {
			if n := d.counts[id]; n <= panelPageSize {
				delete(g.pages, id)
			} else {
				g.pages[id] = min(page, (n-1)/panelPageSize)
			}
		}
	})
	ui.ScrollView().Label("分组收藏").Style(stretch, s.Padding(panelPadding), s.Gap(sectionGap), s.TextColor(ink)).Children(func() {
		ui.Show(func() bool { return len(a.data.Get().config.Items) == 0 }, func() {
			ui.Column().Style(center, s.Gap(6), s.Grow(1), s.TextColor(muted)).Children(func() {
				icon(allIcon, 24)
				ui.Text("还没有收藏").Style(s.FontWeight(s.Medium), s.TextColor(ink))
				ui.Text("请在主窗口添加文件或文件夹").Style(caption)
			})
		})
		ui.For(func() []panelSection { return panelSections(a.data.Get()) },
			func(group panelSection) string { return group.id },
			func(group panelSection) { g.section(group, open) })
	})
}

var (
	prevPageIcon = lineIcon("M15 6l-6 6 6 6")
	nextPageIcon = lineIcon("M9 6l6 6-6 6")
)

func (g *panelGrid) section(group panelSection, open func(model.Item)) {
	n := len(group.cells)
	last := (n - 1) / panelPageSize
	page := ui.NewSignal(min(g.pages[group.id], last))
	ui.Column().Style(s.Height(sectionHeight(n)), s.NoShrink(true), s.Padding(sectionPadding),
		s.Radius(16), s.Background(tile.Alpha(0.85))).Children(func() {
		ui.Row().Style(row, s.Height(sectionHeader), s.Padding(0, 2, 0, 6), s.Gap(6)).Children(func() {
			ui.Text(group.name).Style(s.SingleLine(true), s.FontWeight(s.Semibold), s.FontSize(14)).TooltipTruncated()
			ui.Text(strconv.Itoa(n)).Style(caption, s.NoShrink(true), s.Background(quiet), s.Padding(2, 6), s.Radius(10))
			if last == 0 {
				return
			}
			ui.Box().Style(s.Grow(1))
			arrow := func(label string, glyph *ui.SVG, delta, limit int) {
				ui.Button("").Label(group.name+label).Style(flat, s.Padding(0), s.Width(28), s.Height(28),
					s.Radius(14), s.TextColor(primary)).Disabled(func() bool { return page.Get() == limit }).
					OnClick(func() {
						g.pages[group.id] = page.Peek() + delta
						page.Set(g.pages[group.id])
					}).Children(func() { icon(glyph, 16) })
			}
			arrow("上一页", prevPageIcon, -1, 0)
			ui.Text(func() string { return fmt.Sprintf("%d/%d", page.Get()+1, last+1) }).Style(caption, s.NoShrink(true))
			arrow("下一页", nextPageIcon, 1, last)
		})
		ui.DynamicOn(page.Get, func(index int) {
			start := index * panelPageSize
			ui.Box().Style(s.Columns(s.Repeat(panelColumns, s.Fr(1))), s.Gap(cellGap)).Children(func() {
				for _, cell := range group.cells[start:min(n, start+panelPageSize)] {
					g.cell(*cell.item, cell.missing, open)
				}
			})
		})
	})
}

func (g *panelGrid) cell(it model.Item, missing bool, open func(model.Item)) {
	button := ui.Button("").Label(it.Name).Style(flat, s.Height(cellHeight), s.MinWidth(0), s.Padding(4),
		s.Radius(12), s.Direction(s.Vertical), s.Gap(5), s.TextColor(ink)).OnClick(func() { open(it) })
	if missing {
		button.Style(s.TextColor(muted))
	}
	button.Children(func() {
		g.icons.cellIcon(it, missing)
		ui.Row().Style(row, s.Width(s.Fill), s.Justify(s.Center), s.Gap(3)).Children(func() {
			ui.Text(it.Name).Style(s.SingleLine(true), s.FontSize(12)).TooltipTruncated()
			if missing {
				ui.Text("失效").Style(s.NoShrink(true), s.FontSize(10), s.TextColor(muted), s.Background(quiet), s.Padding(1, 3), s.Radius(4))
			}
		})
	})
}
