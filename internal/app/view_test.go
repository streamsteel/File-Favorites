package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/store"

	"github.com/egoist/mygo/ui"
)

type screen struct {
	*ui.Tester
	a *App
	t *testing.T
}

func launch(t *testing.T, a *App) *screen {
	t.Helper()
	if os.Getenv(store.Env) == "" {
		t.Fatal("test requires isolated config")
	}
	tt := ui.NewTesterWith(a.View, 1120, 704, ui.TesterOptions{ReduceMotion: true})
	s := &screen{tt, a, t}
	t.Cleanup(func() {
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked reads: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("static effects: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("writes during render: %v", got)
		}
		tt.Close()
	})
	s.settle()
	return s
}

func (s *screen) settle() {
	s.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	s.Frame()
	for s.a.busy.Peek() {
		if time.Now().After(deadline) {
			s.t.Fatalf("timeout: %q", s.Texts())
		}
		runtime.Gosched()
		s.Frame()
	}
	s.Advance(300 * time.Millisecond)
}

func (s *screen) bounds(label string) ui.Rect {
	s.t.Helper()
	r, ok := s.Find(label)
	if !ok {
		s.t.Fatalf("missing %q, visible %q", label, s.Texts())
	}
	return r
}

func (s *screen) click(label string) {
	s.t.Helper()
	if err := s.Click(label); err != nil {
		s.t.Fatalf("click %q: %v, visible %q", label, err, s.Texts())
	}
	s.settle()
}

func (s *screen) want(labels ...string) {
	s.t.Helper()
	for _, label := range labels {
		s.bounds(label)
	}
}

func testConfig(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "favorites.json")
	t.Setenv(store.Env, p)
	return p
}

func testFile(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("fixture: "+name), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWindowAndRefresh(t *testing.T) {
	p := testConfig(t)
	dir := t.TempDir()
	c := model.Empty()
	g, err := c.SaveGroup("", "项目")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 6 {
		file := testFile(t, dir, fmt.Sprintf("报告%d.pdf", i))
		if _, err := c.Add([]model.File{{Path: file}}, g); err != nil {
			t.Fatal(err)
		}
	}
	missing := filepath.Join(dir, "恢复.txt")
	if _, err := c.Add([]model.File{{Path: missing}}, model.All); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(p, c); err != nil {
		t.Fatal(err)
	}
	s := launch(t, New())
	s.want("全部收藏", "未分组", "项目", "7 项", "刷新", "搜索收藏", "添加", "配置管理", "新建分组", "排序方式", "文件不存在")
	first := s.bounds("报告0.pdf")
	if s.bounds("报告4.pdf").Y != first.Y || s.bounds("报告5.pdf").Y <= first.Y {
		t.Fatal("expected five columns")
	}
	s.Resize(800, 520)
	if s.bounds("报告3.pdf").Y <= s.bounds("报告0.pdf").Y {
		t.Fatal("grid did not reflow")
	}
	s.Resize(1120, 704)
	light := s.Image().RGBAAt(8, 8)
	s.SetDark(true)
	s.settle()
	if dark := s.Image().RGBAAt(8, 8); dark.R >= light.R || dark.R >= 80 {
		t.Fatalf("theme did not change: %v %v", light, dark)
	}
	s.SetDark(false)
	s.click("项目")
	s.want("6 项")
	s.click("搜索收藏")
	s.Type("no-such-text")
	s.want("没有匹配的收藏")
	s.click("清空搜索")
	s.click("未分组")
	s.want("1 项", "文件不存在")
	testFile(t, dir, "恢复.txt")
	s.Advance(time.Minute)
	if !s.HasText("文件不存在") {
		t.Fatal("unexpected background refresh")
	}
	s.click("刷新")
	if s.HasText("文件不存在") {
		t.Fatal("manual refresh missed restored file")
	}
}

func TestEmptyAndDamaged(t *testing.T) {
	p := testConfig(t)
	if err := os.WriteFile(p, []byte("{oops"), 0600); err != nil {
		t.Fatal(err)
	}
	s := launch(t, New())
	if !s.HasText("原文件备份在") || !s.HasText(".broken-") {
		t.Fatal(s.Texts())
	}
	s.click("知道了")
	s.want("还没有收藏", "0 项")
}
