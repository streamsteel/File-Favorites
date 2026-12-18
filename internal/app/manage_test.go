package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/platform"
	"github.com/streamsteel/File-Favorites/internal/store"
	"github.com/streamsteel/File-Favorites/internal/testutil"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (s *screen) right(label string) {
	s.t.Helper()
	if err := s.RightClick(label); err != nil {
		s.t.Fatal(err)
	}
	s.settle()
}

func (s *screen) double(label string) {
	s.t.Helper()
	// MyGo restarts the click count when the target changes.
	p := s.bounds(label).Center()
	s.ClickCount(p, 1)
	s.ClickCount(p, 2)
	s.settle()
}

func (s *screen) replace(label, value string) {
	s.t.Helper()
	s.click(label)
	s.Key(ui.Cmd, ui.KeyA)
	s.Type(value)
}

func (s *screen) drag(from, to string) {
	s.t.Helper()
	s.Drag(s.bounds(from).Center(), s.bounds(to).Center())
	s.settle()
}

func (s *screen) key(k ui.Key) { s.Key(0, k); s.settle() }

func manage(t *testing.T) (*screen, *fakeDesktop, model.Config) {
	t.Helper()
	p := testConfig(t)
	root := t.TempDir()
	c := model.Empty()
	g, err := c.SaveGroup("", "工作")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.SaveGroup("", "归档"); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(root, "项目目录")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	files := []model.File{
		{Path: testFile(t, root, "Z 文档.txt")}, {Path: folder, IsDir: true},
		{Path: testFile(t, root, "安全确认.sh")}, {Path: filepath.Join(root, "失效.pdf")},
		{Path: testFile(t, root, "A.csv")},
	}
	if _, err := c.Add(files, g); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(p, c); err != nil {
		t.Fatal(err)
	}
	system := &fakeDesktop{}
	s := launch(t, fakeApp(system))
	t.Cleanup(func() {
		for _, i := range []int{0, 2, 4} {
			it := c.Items[i]
			data, err := os.ReadFile(it.Path)
			if err != nil || string(data) != "fixture: "+it.Name {
				t.Errorf("source changed for %s: %v", it.Name, err)
			}
		}
		if stat, err := os.Stat(folder); err != nil || !stat.IsDir() {
			t.Errorf("source folder changed: %v", err)
		}
	})
	return s, system, c
}

func TestOpenAndKeyboard(t *testing.T) {
	s, f, c := manage(t)
	first, dir, program := c.Items[0], c.Items[1], c.Items[2]
	s.click(first.Name)
	if s.a.selected.Peek() != first.ID || len(f.opened) != 0 {
		t.Fatal("single click must only select")
	}
	s.key(ui.KeyRight)
	if s.a.selected.Peek() != dir.ID {
		t.Fatal("arrow did not move")
	}
	s.key(ui.KeyEnter)
	s.double(first.Name)
	s.double(dir.Name)
	if !slices.Equal(f.opened, []string{dir.Path, first.Path, dir.Path}) {
		t.Fatalf("open calls: %q", f.opened)
	}
	s.double(program.Name)
	s.want("确认运行程序？", "确认运行", "取消")
	if !s.HasText(program.Path) || len(f.opened) != 3 {
		t.Fatal("program ran before confirmation")
	}
	s.key(ui.KeyEnter)
	if len(f.opened) != 3 {
		t.Fatal("Enter ran a program")
	}
	s.double(program.Name)
	s.click("确认运行")
	if len(f.opened) != 4 || f.opened[3] != program.Path {
		t.Fatalf("program: %q", f.opened)
	}
	f.err = errors.New("no default handler")
	s.double(first.Name)
	if !s.HasText("打开「Z 文档.txt」失败") || !s.HasText(f.err.Error()) {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	s.click(first.Name)
	s.key(ui.KeyDelete)
	s.want("移除收藏？")
	s.click("取消")
	if len(readConfig(t, s.a.path).Items) != 5 {
		t.Fatal("removed without permission")
	}
	s.click(first.Name)
	s.key(ui.KeyDelete)
	s.click("确认移除")
	if len(readConfig(t, s.a.path).Items) != 4 {
		t.Fatal("not removed")
	}
}

func TestMissingAndRelocate(t *testing.T) {
	s, f, c := manage(t)
	lost := c.Items[3]
	s.double(lost.Name)
	s.want("重新定位…", "从收藏中移除")
	if len(f.opened) > 0 {
		t.Fatal("missing file opened")
	}
	s.click("从收藏中移除")
	s.click("取消")
	s.right(lost.Name)
	s.click("重新定位…")
	f.files = []string{c.Items[0].Path}
	s.click("选择文件")
	if !s.HasText("该路径已收藏") {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	f.files = []string{testFile(t, t.TempDir(), "找到.pdf")}
	s.double(lost.Name)
	s.click("重新定位…")
	s.click("选择文件")
	s.want("找到.pdf")
	located := readConfig(t, s.a.path).Items[3]
	if located.ID != lost.ID || located.Path != f.files[0] || s.HasText("文件不存在") {
		t.Fatalf("bad location %+v", located)
	}
	s.double("找到.pdf")
	if !slices.Equal(f.opened, f.files) {
		t.Fatal(f.opened)
	}
}

func TestCardMenuAndEdit(t *testing.T) {
	s, f, c := manage(t)
	it := c.Items[0]
	s.right(it.Name)
	s.want("打开", platform.RevealLabel(), "复制绝对路径", "编辑收藏", "移动到分组", "从收藏中移除")
	s.click("打开")
	s.right(it.Name)
	s.click(platform.RevealLabel())
	s.right(it.Name)
	s.click("复制绝对路径")
	for _, got := range [][]string{f.opened, f.revealed, f.copied} {
		if !slices.Equal(got, []string{it.Path}) {
			t.Fatalf("call %q", got)
		}
	}
	s.right(it.Name)
	s.click("编辑收藏")
	s.want("收藏路径", "显示名", "选择分组", "组内位置", "备注", "保存修改")
	s.replace("收藏路径", "changed")
	s.replace("显示名", "展示名称")
	s.replace("备注", "可查询备注")
	s.replace("组内位置", "2")
	s.click("保存修改")
	revised := readConfig(t, s.a.path)
	if v := revised.Items[1]; v.Name != "展示名称" || v.Note != "可查询备注" || v.ID != it.ID || v.Path != it.Path {
		t.Fatalf("edit %+v, UI: %q", v, s.Texts())
	}
	s.click("搜索收藏")
	s.Type("查询备注")
	s.want("展示名称", "1 项")
	s.key(ui.KeyEscape)
	s.right("展示名称")
	if err := s.Hover("移动到分组"); err != nil {
		t.Fatal(err)
	}
	s.Advance(time.Second)
	s.click("归档")
	got, _ := readConfig(t, s.a.path).Item(it.ID)
	if got.GroupID != c.Groups[1].ID {
		t.Fatalf("move failed: %+v", got)
	}
	s.right("展示名称")
	s.click("从收藏中移除")
	s.click("确认移除")
	if _, ok := readConfig(t, s.a.path).Item(it.ID); ok {
		t.Fatal("remove failed")
	}
}

func TestGroupsAndBlankMenu(t *testing.T) {
	s, _, c := manage(t)
	area := s.bounds("收藏区域")
	s.RightClickAt(ui.Point{X: area.X + 100, Y: area.Y + area.H - 40})
	s.settle()
	s.want("添加文件", "添加文件夹", "粘贴路径添加", "新建分组")
	s.click("新建分组")
	s.Type("新项目")
	s.click("保存分组")
	s.want("新项目", "还没有收藏")
	s.right("新项目")
	s.click("重命名分组")
	s.replace("分组名称", "新名称")
	s.click("保存分组")
	s.want("新名称")
	s.drag("新名称", "工作")
	if got := readConfig(t, s.a.path); got.Groups[0].Name != "新名称" {
		t.Fatalf("group order: %+v", got.Groups)
	}
	s.right("工作")
	s.click("删除分组")
	s.want("删除分组？")
	s.click("取消")
	s.right("工作")
	s.click("删除分组")
	s.click("删除分组")
	got := readConfig(t, s.a.path)
	if len(got.Groups) != 2 || got.Counts()[""] != len(c.Items) {
		t.Fatalf("migration: %+v", got)
	}
	s.click("未分组")
	s.want("5 项", c.Items[0].Name)
}

func TestGridDragAndSort(t *testing.T) {
	s, _, c := manage(t)
	s.click("工作")
	s.drag(c.Items[0].Name, c.Items[2].Name)
	if got := readConfig(t, s.a.path); got.Items[2].ID != c.Items[0].ID {
		t.Fatalf("order: %+v", got.Items)
	}
	s.drag(c.Items[0].Name, "归档")
	if got := readConfig(t, s.a.path); got.Counts()[c.Groups[1].ID] != 1 {
		t.Fatal("drop to group failed")
	}
	s.want("1 项", c.Items[0].Name)
	s.click("全部收藏")
	for _, tc := range []struct {
		label string
		order model.Sort
	}{{"名称", model.Name}, {"添加时间", model.Created}, {"类型", model.Type}, {"自定义顺序", model.Custom}} {
		s.click("排序方式")
		s.click(tc.label)
		expected := readConfig(t, s.a.path).Filter(model.All, "", tc.order)
		if s.a.order.Peek() != tc.order || !slices.Equal(s.a.visible.Peek(), expected) {
			t.Errorf("sort %s", tc.label)
		}
	}
}

func TestConfigMenu(t *testing.T) {
	s, f, c := manage(t)
	f.export = filepath.Join(t.TempDir(), "导出.json")
	s.click("配置管理")
	s.click("导出配置")
	testutil.AssertCatalog(t, readConfig(t, f.export), c)
	f.files = []string{testFile(t, t.TempDir(), "bad.json")}
	s.click("配置管理")
	s.click("导入配置")
	if !strings.Contains(s.a.issue.Peek(), "导入失败") {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	testutil.AssertCatalog(t, readConfig(t, s.a.path), c)
	other := model.Empty()
	if _, err := other.Add([]model.File{{Path: c.Items[0].Path}, {Path: t.TempDir(), IsDir: true}}, ""); err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(t.TempDir(), "导入.json")
	if err := store.Save(in, other); err != nil {
		t.Fatal(err)
	}
	f.files = []string{in}
	load := func() {
		s.click("配置管理")
		s.click("导入配置")
		s.want("合并", "替换…")
		if !f.picks[len(f.picks)-1].JSON {
			t.Fatal("wanted JSON filter")
		}
	}
	load()
	s.click("合并")
	merged := readConfig(t, s.a.path)
	if len(merged.Items) != 6 || merged.Items[0].ID != c.Items[0].ID {
		t.Fatal("merge failed")
	}
	load()
	s.click("替换…")
	s.want("确认替换全部收藏？")
	s.click("取消")
	testutil.AssertCatalog(t, readConfig(t, s.a.path), merged)
	load()
	s.click("替换…")
	s.click("确认替换")
	testutil.AssertCatalog(t, readConfig(t, s.a.path), other)
}

// The minimum window height includes the system title bar on macOS.
func TestCompactLongGroup(t *testing.T) {
	s, _, c := manage(t)
	s.Resize(800, 488)
	s.right(c.Items[0].Name)
	s.click("编辑收藏")
	if r := s.bounds("保存修改"); r.Y+r.H > 480 {
		t.Fatalf("editor clipped: %v", r)
	}
	s.click("取消")
	s.click("新建分组")
	name := strings.Repeat("很长的中文分组", 6)
	s.Type(name)
	s.click("保存分组")
	s.want(name, "还没有收藏")
	// DirectWrite and Core Text use different font metrics. Measure the same
	// labels at their natural width before checking the constrained layout.
	ref := ui.NewTester(func() {
		ui.Current().SetThemes(lightTheme(), darkTheme())
		ui.Row().Children(func() {
			ui.Text("File Favorites").Style(style.FontSize(16), style.FontWeight(style.Semibold), style.SingleLine(true))
			ui.Text("0 项").Style(caption, style.Padding(4, 10))
		})
	}, 800, 80)
	defer ref.Close()
	ref.Frame()
	for _, label := range []string{"File Favorites", "0 项"} {
		natural, ok := ref.Find(label)
		if !ok || natural.W <= 0 {
			t.Fatalf("cannot measure %q", label)
		}
		if r := s.bounds(label); r.W < natural.W {
			t.Errorf("%q clipped: width %v, need %v", label, r.W, natural.W)
		}
	}
	if r := s.bounds("添加"); r.X+r.W > 800 {
		t.Errorf("toolbar clipped: %v", r)
	}
	if r := s.bounds("File Favorites"); r.X < 0 || r.X+r.W > 208 {
		t.Errorf("brand clipped: %v", r)
	}
}

func TestEditGroupAndValidatePosition(t *testing.T) {
	s, _, c := manage(t)
	it := c.Items[0]
	s.click("工作")
	s.right(it.Name)
	s.click("编辑收藏")
	s.replace("组内位置", "6")
	s.click("保存修改")
	if !s.HasText("组内位置应为 1 到 5") {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	s.click("选择分组")
	s.click("归档")
	s.click("保存修改")
	got := readConfig(t, s.a.path)
	moved, ok := got.Item(it.ID)
	if !ok || moved.GroupID != c.Groups[1].ID || got.Position(it.ID) != 1 || s.a.selected.Peek() != it.ID {
		t.Fatalf("group edit failed: %+v, %q", moved, s.Texts())
	}
	s.want("1 项", it.Name)
}

func TestSortedDragAndBlankDrop(t *testing.T) {
	s, _, c := manage(t)
	s.click("排序方式")
	s.click("名称")
	s.drag(c.Items[0].Name, c.Items[2].Name)
	s.want("请先切换到「自定义顺序」再拖动排序")
	testutil.AssertCatalog(t, readConfig(t, s.a.path), c)
	s.click("排序方式")
	s.click("自定义顺序")
	r := s.bounds("收藏区域")
	s.Drag(s.bounds(c.Items[0].Name).Center(), ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 40})
	s.settle()
	updated := readConfig(t, s.a.path)
	if updated.Items[len(c.Items)-1].ID != c.Items[0].ID {
		t.Fatalf("drop at end failed: %+v", updated.Items)
	}
}

func TestDesktopFailureAndExportCancel(t *testing.T) {
	s, f, c := manage(t)
	s.click("配置管理")
	s.click("导出配置")
	if s.a.Saving() || s.a.issue.Peek() != "" {
		t.Fatal("canceling the picker should not start a write")
	}
	f.export = c.Items[0].Path
	s.click("配置管理")
	s.click("导出配置")
	if s.a.Saving() || !s.HasText("不能覆盖收藏的源文件") {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	f.err = errors.New("access denied")
	for _, action := range []string{platform.RevealLabel(), "复制绝对路径"} {
		s.right(c.Items[0].Name)
		s.click(action)
		if !s.HasText(f.err.Error()) {
			t.Fatalf("%s silently failed: %q", action, s.Texts())
		}
		s.click("知道了")
	}
	testutil.AssertCatalog(t, readConfig(t, s.a.path), c)
}
