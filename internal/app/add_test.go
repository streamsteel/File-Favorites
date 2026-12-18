package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/platform"
	"github.com/streamsteel/File-Favorites/internal/store"

	"github.com/egoist/mygo/ui"
)

type fakeDesktop struct {
	opened, revealed, copied []string
	export                   string
	files                    []string
	picks                    []platform.Picker
	err                      error
}

func (f *fakeDesktop) SaveAs() (string, error) { return f.export, f.err }

func (f *fakeDesktop) Open(p string) error { f.opened = append(f.opened, p); return f.err }

func (f *fakeDesktop) Reveal(p string) error { f.revealed = append(f.revealed, p); return f.err }

func (f *fakeDesktop) Copy(p string) error { f.copied = append(f.copied, p); return f.err }

func (f *fakeDesktop) Pick(p platform.Picker) ([]string, error) {
	f.picks = append(f.picks, p)
	return f.files, f.err
}

func fakeApp(f *fakeDesktop) *App { a := New(); a.system = f; return a }

func readConfig(t *testing.T, p string) model.Config {
	t.Helper()
	c, backup, err := store.Load(p)
	if err != nil || backup != "" {
		t.Fatalf("load %q: backup=%q %v", p, backup, err)
	}
	return c
}

func TestExternalDropAndRestart(t *testing.T) {
	p := testConfig(t)
	dir := t.TempDir()
	f := testFile(t, dir, "报告.xyz")
	other := testFile(t, dir, "项目表.csv")
	c := model.Empty()
	group, err := c.SaveGroup("", "工作组")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(p, c); err != nil {
		t.Fatal(err)
	}
	s := launch(t, New())
	grid := s.bounds("收藏区域").Center()
	if !s.DragFiles(grid) || !s.HasText("松开以添加到「未分组」") {
		t.Fatalf("drag grid %q", s.Texts())
	}
	s.DragFilesOut()
	if s.HasText("松开以添加") {
		t.Fatal("hover not cleared")
	}
	if !s.DropFiles(grid, f, dir) {
		t.Fatal("drop grid")
	}
	s.settle()
	s.want("报告.xyz", "2 项")
	side := s.bounds("工作组").Center()
	if !s.DragFiles(side) || !s.HasText("松开添加到工作组") {
		t.Fatalf("hover group %q", s.Texts())
	}
	if !s.DropFiles(side, other) {
		t.Fatal("drop group")
	}
	s.settle()
	s.want("项目表.csv", "1 项")
	s.click("搜索收藏")
	s.Type("nothing")
	if !s.DropFiles(grid, f) {
		t.Fatal("duplicate drop")
	}
	s.settle()
	stored := readConfig(t, p)
	if len(stored.Items) != 3 || stored.Items[2].GroupID != group || stored.Items[0].GroupID != "" || !stored.Items[1].IsDir || stored.Items[0].Path != f {
		t.Fatal(stored)
	}
	if s.a.selected.Peek() != stored.Items[0].ID || s.a.group.Peek() != model.Ungrouped || !s.HasText("已定位") {
		t.Fatalf("duplicate: %q", s.Texts())
	}
	restarted := launch(t, New())
	if !reflect.DeepEqual(stored, restarted.a.data.Peek().config) {
		t.Fatal("restart lost data")
	}
}

func TestPickAndPaste(t *testing.T) {
	p := testConfig(t)
	dir := t.TempDir()
	f, g := testFile(t, dir, "文件 1.md"), testFile(t, dir, "无后缀")
	system := &fakeDesktop{}
	s := launch(t, fakeApp(system))
	for _, tc := range []struct {
		menu  string
		dir   bool
		paths []string
	}{
		{"添加文件", false, []string{f, g}}, {"添加文件夹", true, []string{dir}}, {"添加文件", false, nil},
	} {
		system.files = tc.paths
		s.click("添加")
		s.click(tc.menu)
		pick := system.picks[len(system.picks)-1]
		if !pick.Multiple || pick.Directory != tc.dir {
			t.Fatal(pick)
		}
	}
	if len(readConfig(t, p).Items) != 3 {
		t.Fatal("picker did not persist")
	}
	s.click("添加")
	s.click("粘贴路径添加")
	s.Type(testFile(t, dir, "测试文档.txt"))
	s.Key(0, ui.KeyEnter)
	s.settle()
	s.want("测试文档.txt")
	s.click("添加")
	s.click("粘贴路径添加")
	s.Type(dir)
	s.click("添加收藏")
	if !s.HasText("已定位") || len(readConfig(t, p).Items) != 4 {
		t.Fatal(s.Texts())
	}
	system.err = errors.New("测试选择失败")
	s.click("添加")
	s.click("添加文件")
	s.want("测试选择失败")
}

func TestBadPathsAndWriteFailure(t *testing.T) {
	for _, tc := range []struct{ name, value, reason string }{
		{"empty", "", "请输入文件或文件夹路径"}, {"relative", "abc", "绝对路径，不能使用"}, {"missing", filepath.Join(t.TempDir(), "lost"), "文件不存在，请检查"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testConfig(t)
			s := launch(t, New())
			s.click("添加")
			s.click("粘贴路径添加")
			if tc.value != "" {
				s.Type(tc.value)
			}
			s.click("添加收藏")
			if !strings.Contains(s.a.issue.Peek(), tc.reason) {
				t.Fatal(s.Texts())
			}
			if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("invalid path saved")
			}
			s.click("知道了")
			s.want("绝对路径")
		})
	}
	p := testConfig(t)
	s := launch(t, New())
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	if !s.DropFiles(s.bounds("收藏区域").Center(), t.TempDir()) {
		t.Fatal("drop rejected")
	}
	s.settle()
	if !s.HasText("保存失败") || len(s.a.data.Peek().config.Items) != 0 {
		t.Fatalf("write failed but UI changed: %q", s.Texts())
	}
}

func TestMixedDropAndDistantDuplicate(t *testing.T) {
	p := testConfig(t)
	dir := t.TempDir()
	var paths []string
	for i := range 100 {
		paths = append(paths, testFile(t, dir, fmt.Sprintf("示例-%03d.test", i)))
	}
	s := launch(t, New())
	target := s.bounds("收藏区域")
	if !s.DropFiles(target.Center(), append(paths, filepath.Join(dir, "失效"))...) {
		t.Fatal("multi drop")
	}
	s.settle()
	if !s.HasText("部分路径未添加") || len(readConfig(t, p).Items) != 100 {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	if !s.DropFiles(target.Center(), paths[99]) {
		t.Fatal("drop duplicate")
	}
	s.settle()
	last := s.bounds("示例-099.test")
	if !target.Contains(last.Center()) || s.a.selected.Peek() != s.a.data.Peek().config.Items[99].ID {
		t.Fatalf("duplicate not visible: %v in %v", last, target)
	}
}
