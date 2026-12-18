package app

import (
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/settings"
	"github.com/streamsteel/File-Favorites/internal/store"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
)

func TestBallWindowLifecycle(t *testing.T) {
	testConfig(t)
	apptest.Reset()
	a := New()
	a.startBall()
	w := a.ball.win
	t.Cleanup(w.Destroy)
	if w.IsVisible() || !w.IsPanel() || !w.IsAlwaysOnTop() || w.IsResizable() {
		t.Fatal("expected a hidden, fixed-size, always-on-top panel")
	}
	p := settings.Default()
	for _, on := range []bool{true, false, true} {
		p.Enabled = on
		p.Opacity = 70
		a.applyPreferences(p)
		if w.IsVisible() != on || w.IsFocused() || w.Opacity() != 0.7 {
			t.Fatalf("enabled=%v: visible=%v focus=%v opacity=%v", on, w.IsVisible(), w.IsFocused(), w.Opacity())
		}
	}
	if len(apptest.Windows()) != 1 {
		t.Fatal("re-enabling the ball created another window")
	}
	p.Size = settings.MaxSize
	a.applyPreferences(p)
	if r := w.Bounds(); r.Width != p.Size+2*ballMargin || r.Height != r.Width {
		t.Fatalf("resized bounds %+v", r)
	}
}

// The fake window supplies native screen coordinates. The Tester mounts the
// ball's view once and drives its pointer events and frame clock.
func ballTester(t *testing.T, a *App, p settings.Config) (*ball, *ui.Tester) {
	t.Helper()
	win := mygo.NewWindow(mygo.WindowOptions{Hidden: true, DisableFocus: true, Content: ui.View(func() {})})
	t.Cleanup(win.Destroy)
	// NewWindow queues its initial mount. Finish that turn on the fake
	// desktop before the Tester installs its process-wide diagnostics.
	if win.IsVisible() {
		t.Fatal("test window shown before configuration")
	}
	b := &ball{app: a, win: win, local: ui.NewSignal(mygo.Rectangle{})}
	a.ball = b
	span := float32(p.Size + 2*ballMargin)
	tt := ui.NewTester(b.view, span, span)
	t.Cleanup(func() {
		if u, e, w := tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(); len(u)+len(e)+len(w) != 0 {
			t.Errorf("untracked=%v static=%v owned writes=%v", u, e, w)
		}
		tt.Close()
	})
	a.applyPreferences(p)
	tt.Frame()
	return b, tt
}

func TestBallHoverAndHalfHide(t *testing.T) {
	testConfig(t)
	d := mygo.Screen.PrimaryDisplay()
	p := settings.Default()
	p.Position = dockPosition(d.WorkArea.X, d.WorkArea.Y+100, p.Size, d)
	b, tt := ballTester(t, New(), p)
	full, half := p.Position.X, p.Position.X-p.Size/2
	check := func(want int) {
		t.Helper()
		if b.at.X != want || b.frame.Running() || b.win.IsFocused() {
			t.Fatalf("x=%d want %d, running=%v, focused=%v", b.at.X, want, b.frame.Running(), b.win.IsFocused())
		}
		r, ok := tt.Find("桌面悬浮球")
		if !ok || int(r.X)+b.win.Bounds().X != want || int(r.W) != p.Size {
			t.Fatalf("circle drawn at %+v, expected screen x=%d", r, want)
		}
	}
	check(half)
	inside := ui.Point{X: 12, Y: 34}
	outside := ui.Point{X: 66, Y: 66}
	tt.MoveTo(inside)
	tt.Advance(32 * time.Millisecond)
	if b.at.X <= half || b.at.X >= full || !b.frame.Running() {
		t.Fatalf("slide did not interpolate: %v", b.at)
	}
	tt.Advance(slideDuration)
	check(full)
	tt.MoveTo(outside)
	tt.Advance(150 * time.Millisecond)
	check(full)
	tt.MoveTo(inside)
	tt.Advance(time.Second)
	check(full)
	tt.MoveTo(outside)
	tt.Advance(time.Second)
	check(half)
	p.HalfHide = false
	b.app.applyPreferences(p)
	tt.Advance(slideDuration)
	check(full)
}

func TestBallDragThresholdAndSave(t *testing.T) {
	testConfig(t)
	main := launch(t, New())
	b, tt := ballTester(t, main.a, settings.Default())
	original := b.at
	center := ui.Point{X: 34, Y: 34}
	tt.PressButton(center, 0, 1)
	tt.MoveTo(ui.Point{X: 38, Y: 34})
	tt.Release(ui.Point{X: 38, Y: 34})
	if b.at != original || b.app.showRequested || b.app.prefs.Peek().Position.Placed {
		t.Fatal("four DIPs of motion should still be a single click")
	}
	tt.PressButton(center, 0, 2)
	tt.MoveTo(ui.Point{X: 31, Y: 38})
	if !b.dragging || b.at.X != original.X-3 || b.at.Y != original.Y+4 {
		t.Fatalf("expected drag at five DIPs, got %+v", b.at)
	}
	// The window moved along with the pointer, so release at the same grip.
	tt.Release(center)
	if b.down || b.dragging || b.app.showRequested {
		t.Fatal("drag with double-click count must not activate the main window")
	}
	finishPreferences(t, main)
	p, backup, err := store.LoadSettings(main.a.settingsPath)
	if err != nil || backup != "" || !p.Position.Placed || p.Position != b.place || p.Position.Edge != "" {
		t.Fatalf("persisted position %+v, backup=%q, err=%v", p.Position, backup, err)
	}
	tt.ClickCount(center, 1)
	tt.ClickCount(center, 2)
	if !b.app.showRequested {
		t.Fatal("stationary double click did not request the main window")
	}
}
