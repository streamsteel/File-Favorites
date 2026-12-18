package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func panelCatalog(t *testing.T, counts ...int) model.Config {
	t.Helper()
	c := model.Empty()
	dir := t.TempDir()
	for i, n := range counts {
		group := model.Ungrouped
		if i > 0 {
			group = fmt.Sprintf("组%d", i)
			c.Groups = append(c.Groups, model.Group{ID: group, Name: group, Order: i - 1})
		}
		for j := range n {
			name := fmt.Sprintf("文件%d-%02d", i, j+1)
			c.Items = append(c.Items, model.Item{ID: name, Name: name, GroupID: group,
				Path: filepath.Join(dir, name), Order: len(c.Items)})
		}
	}
	return c
}

func gridScreen(t *testing.T, d *catalog, open func(model.Item)) (*screen, *ui.Signal[bool]) {
	t.Helper()
	testConfig(t)
	a := New()
	a.data.Set(d)
	a.query.Set("主窗口没有匹配项")
	a.order.Set(model.Name)
	var grid panelGrid
	grid.icons.fileIcon = func(string, int) ([]byte, error) { return nil, os.ErrNotExist }
	mounted := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Current().SetThemes(lightTheme(), darkTheme())
		ui.Column().Style(stretch, s.BorderWidth(1), s.BorderColor(outline)).Children(func() {
			ui.Show(mounted, func() { grid.view(a, open) })
		})
	}, 328, float32(panelHeight(d)))
	t.Cleanup(func() {
		if u, e, w := tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(); len(u)+len(e)+len(w) != 0 {
			t.Errorf("untracked=%v static=%v owned writes=%v", u, e, w)
		}
		tt.Close()
	})
	tt.Frame()
	return &screen{tt, a, t}, mounted
}

func TestPanelGridLayout(t *testing.T) {
	c := panelCatalog(t, 1, 0, 10, 1)
	c.Groups[2], c.Groups[1] = c.Groups[1], c.Groups[2]
	c.Items[1], c.Items[3] = c.Items[3], c.Items[1]
	g := strings.Repeat("工作文件", 20)
	c.Groups[2].Name = g
	c.Items[1].Name = strings.Repeat("测试文档", 15) + ".txt"
	d := snapshot(c, map[string]string{c.Items[1].ID: "无权访问"})
	var opened []string
	screen, _ := gridScreen(t, d, func(it model.Item) { opened = append(opened, it.ID) })
	screen.want("未分组", "组3", g, "10", "1/2", "失效")
	for _, absent := range []string{"全部收藏", "组1", "文件2-10", "搜索", "添加", "编辑"} {
		if screen.HasText(absent) {
			t.Fatalf("unexpected %q in %q", absent, screen.Texts())
		}
	}
	if panelHeight(d) != 460 || screen.bounds("未分组").Y >= screen.bounds("组3").Y ||
		screen.bounds("组3").Y >= screen.bounds(g).Y {
		t.Fatal("wrong height or group order")
	}
	if screen.bounds(g).W >= 220 || screen.bounds(g+"下一页").X > 300 {
		t.Fatal("long header pushed pager out of view")
	}
	first := screen.bounds(c.Items[1].Name)
	second := screen.bounds(c.Items[2].Name)
	fourth := screen.bounds(c.Items[4].Name)
	if first.W > 100 || first.X >= second.X || second.Y != first.Y || fourth.X != first.X || fourth.Y <= first.Y {
		t.Fatalf("unexpected three-column layout: %+v %+v %+v", first, second, fourth)
	}
	screen.click(c.Items[1].Name)
	screen.click(c.Items[2].Name)
	if !slices.Equal(opened, []string{"文件2-03", "文件2-02"}) {
		t.Fatal("expected both missing and available items to call open", opened)
	}
	if err := screen.RightClick(c.Items[2].Name); err != nil {
		t.Fatal(err)
	}
	if screen.HasText("移除") || screen.DropFiles(second.Center(), c.Items[0].Path) || len(opened) != 2 || screen.a.data.Peek() != d {
		t.Fatal("the panel accepted a management action")
	}
	screen.Scroll(ui.Point{X: 165, Y: 400}, 0, 300)
	screen.settle()
	if screen.bounds(c.Items[1].Name).Y >= first.Y {
		t.Fatal("panel did not scroll")
	}
	screen.click("文件2-09")
}

func TestPanelGridPagination(t *testing.T) {
	c := panelCatalog(t, 0, 20, 10)
	screen, mounted := gridScreen(t, snapshot(c, nil), func(model.Item) {})
	if screen.HasText("未分组") {
		t.Fatal("empty ungrouped section")
	}
	screen.want("1/3", "1/2", "文件1-01", "文件2-01")
	screen.click("组1下一页")
	screen.want("2/3", "文件1-10", "文件2-01")
	screen.click("组2下一页")
	screen.click("组1下一页")
	screen.want("3/3", "文件1-19", "文件1-20", "2/2", "文件2-10")
	if screen.HasText("文件1-01") || screen.HasText("文件2-01") {
		t.Fatal("another page is still present")
	}
	mounted.Set(false)
	screen.Frame()
	if screen.HasText("组1") {
		t.Fatal("panel remained mounted")
	}
	mounted.Set(true)
	screen.settle()
	screen.want("3/3", "文件1-19", "2/2", "文件2-10")
	short := c.Clone()
	short.Items = slices.Delete(short.Items, 18, 20)
	screen.a.data.Set(snapshot(short, nil))
	screen.settle()
	screen.want("文件1-10", "文件2-10")
	screen.a.data.Set(snapshot(c, nil))
	screen.settle()
	screen.want("2/3", "文件1-10", "文件2-10")
	screen.click("组1上一页")
	screen.want("1/3", "文件1-01", "文件2-10")
	screen.a.data.Set(snapshot(panelCatalog(t, 0, 9), nil))
	screen.settle()
	screen.want("文件1-09")
	if screen.HasText("下一页") || screen.HasText("上一页") || screen.HasText("组2") {
		t.Fatal("pager or empty group remained")
	}
}

func TestPanelGridEmptyAndHeight(t *testing.T) {
	empty := snapshot(model.Empty(), nil)
	screen, _ := gridScreen(t, empty, func(model.Item) {})
	if panelHeight(empty) != 130 || !screen.HasText("还没有收藏") {
		t.Fatal("empty state")
	}
	for _, count := range []int{1, 3, 4, 6, 7, 9, 21} {
		d := snapshot(panelCatalog(t, count), nil)
		h := panelHeight(d)
		screen.Resize(328, float32(h))
		screen.a.data.Set(d)
		screen.settle()
		last := screen.bounds(d.config.Items[min(8, count-1)].Name)
		if last.Y+last.H > float32(h) || last.Y+last.H < float32(h-24) || screen.HasText("还没有收藏") {
			t.Fatalf("count %d: height %d, last %+v", count, h, last)
		}
	}
}
