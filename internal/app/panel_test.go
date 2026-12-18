package app

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestPanelOpen(t *testing.T) {
	s, sys, c := manage(t)
	hidden := 0
	var message string
	click := func(it model.Item) {
		message = ""
		s.a.host.Post(func() {
			s.a.openFromPanel(it, func(m string) { message = m }, func() { hidden++ })
		})
		s.settle()
	}
	for _, it := range c.Items[:2] {
		click(it)
	}
	if hidden != 2 || !slices.Equal(sys.opened, []string{c.Items[0].Path, c.Items[1].Path}) {
		t.Fatal(hidden, sys.opened)
	}
	click(c.Items[3])
	if !strings.Contains(message, "文件不存在") || s.a.question.Peek() != nil {
		t.Fatal(message)
	}
	s.a.markMissing(c.Items[3].ID, false)
	click(c.Items[3])
	if !strings.Contains(message, "文件不存在") || s.a.data.Peek().unavailable[c.Items[3].ID] == "" {
		t.Fatal(message)
	}
	sys.err = errors.New("no association")
	click(c.Items[1])
	if !strings.Contains(message, "no association") || hidden != 2 {
		t.Fatal(message, hidden)
	}
	sys.err = nil
	click(c.Items[2])
	if !s.a.showRequested || hidden != 3 || s.a.question.Peek() == nil {
		t.Fatal("program confirmation not shown")
	}
	s.click("取消")
	if len(sys.opened) != 3 {
		t.Fatal("program reached desktop", sys.opened)
	}
	stale := c.Items[0]
	stale.Path = c.Items[1].Path
	click(stale)
	if !strings.Contains(message, "变更") {
		t.Fatal(message)
	}
}

func TestPanelHover(t *testing.T) {
	testConfig(t)
	a := New()
	b, bt := ballTester(t, a, settings.Default())
	win := mygo.NewWindow(mygo.WindowOptions{Hidden: true, DisableFocus: true, Content: ui.View(func() {})})
	t.Cleanup(win.Destroy)
	if win.IsVisible() {
		t.Fatal("expected hidden window")
	}
	p := &quickPanel{win: win, ball: b, mounted: ui.NewSignal(false)}
	b.panel = p
	tt := ui.NewTester(p.view, 328, 160)
	t.Cleanup(func() {
		if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) != 0 {
			t.Error(tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
		}
		tt.Close()
	})
	in, out := ui.Point{X: 34, Y: 34}, ui.Point{X: 67, Y: 67}
	bt.MoveTo(in)
	bt.Advance(50 * time.Millisecond)
	bt.MoveTo(out)
	bt.Advance(time.Second)
	if p.active || win.IsVisible() {
		t.Fatal("opened on a glance")
	}
	bt.MoveTo(in)
	bt.Advance(180 * time.Millisecond)
	tt.Advance(70 * time.Millisecond)
	if !p.active || p.progress <= 0 || p.progress >= 1 || win.IsFocused() {
		t.Fatal("entrance", p.active, p.progress)
	}
	tt.Advance(200 * time.Millisecond)
	if !p.mounted.Peek() || !tt.HasText("还没有收藏") {
		t.Fatal(tt.Texts())
	}
	bt.MoveTo(out)
	bt.Advance(100 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 100, Y: 90})
	bt.Advance(time.Second)
	if !p.active {
		t.Fatal("closed while crossing to panel")
	}
	tt.MoveTo(ui.Point{X: 400, Y: 300})
	bt.Advance(400 * time.Millisecond)
	tt.Advance(48 * time.Millisecond)
	if p.active || !p.reversing {
		t.Fatal("should be sliding out")
	}
	tt.MoveTo(ui.Point{X: 100, Y: 90})
	tt.Advance(220 * time.Millisecond)
	if !p.active || p.progress != 1 {
		t.Fatal("lost pointer on return during slide")
	}
	tt.MoveTo(ui.Point{X: 400, Y: 300})
	bt.Advance(400 * time.Millisecond)
	tt.Advance(time.Second)
	if p.active || p.mounted.Peek() || win.IsVisible() || p.frame.Running() {
		t.Fatal("panel didn't settle")
	}
	cfg := settings.Default()
	cfg.Enabled = false
	a.applyPreferences(cfg)
	b.togglePanel()
	tt.Advance(time.Second)
	if !p.active || b.win.IsVisible() || p.bounds.Width == 0 || win.IsFocused() {
		t.Fatal("shortcut must work independently of the ball")
	}
	b.togglePanel()
	tt.Advance(time.Second)
	if p.active || win.IsVisible() {
		t.Fatal("shortcut didn't hide panel")
	}
}
