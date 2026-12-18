package app

import (
	"math"
	"runtime"
	"time"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	ballMargin    = 6
	slideDuration = 190 * time.Millisecond
)

type ball struct {
	cursor     func() mygo.Point
	panel      *quickPanel
	cancelOpen func()
	app        *App
	win        *mygo.Window
	host       *ui.Context
	frame      *ui.FrameLoop
	config     settings.Config
	place      settings.Position
	area       mygo.Rectangle
	bounds     mygo.Rectangle
	// The native window stays inside the work area. Only the painted circle
	// moves past an edge, so a second display never gets the other half.
	local                *ui.Signal[mygo.Rectangle]
	at, from, to         mygo.Point
	elapsed              time.Duration
	over, down, dragging bool
	start, grip          mygo.Point
	clicks               int
	cancelLeave          func()
}

func (a *App) startBall() {
	b := &ball{app: a, local: ui.NewSignal(mygo.Rectangle{})}
	// In mixed-DPI Windows layouts, the screen DIP coordinates can have
	// gaps. A pointer dragged to another screen must use that screen's scale.
	if runtime.GOOS == "windows" {
		b.cursor = mygo.Screen.CursorScreenPoint
	}
	a.ball = b
	b.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "悬浮球", Width: 68, Height: 68,
		Panel: true, Frameless: true, Transparent: true, AlwaysOnTop: true,
		SkipTaskbar: true, DisableFocus: true, DisableShadow: true, DisableResize: true,
		Hidden: true, Content: ui.View(b.view),
	})
	b.win.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
		}
	})
	off := mygo.Screen.OnDisplaysChanged(func() {
		if b.config.Enabled {
			b.restore(b.config)
		} else if b.panel != nil {
			b.panel.dismiss()
		}
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { off() })
}

func (b *ball) view() {
	c := ui.Current()
	b.host = c
	c.SetThemes(lightTheme(), darkTheme())
	c.Root().Style(s.Background(s.Transparent), s.Overflow(s.Clip))
	b.frame = ui.OnFrame(b.step)
	b.frame.Stop()
	ui.Box().Label("桌面悬浮球").Style(center, s.Position(s.Absolute), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			r := b.local.Get()
			return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.Width), s.Height(r.Height), s.Radius(float32(r.Width)/2))
		}),
		s.Background(primary), s.TextColor(onPrimary),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 5, Color: s.RGBA(0, 0, 0, 0.24)}),
		s.Hover(s.Background(pair("#666BE6", "#D3D6FF"))),
		s.Pressed(s.Background(pair("#4145AE", "#9BA1FF"))),
	).OnHover(b.hover).OnPointer(b.pointer).Children(func() {
		ui.Icon(ballStar).Style(s.Width(func() float32 { return float32(b.local.Get().Width) * 0.58 }),
			s.Height(func() float32 { return float32(b.local.Get().Height) * 0.58 }))
	})
}

var ballStar = artwork("32 32", `<path d="`+starPath+`" transform="translate(-16 -15)" fill="#000"/>`)

func (b *ball) configure(p settings.Config) {
	prev := b.config
	b.config = p
	if !p.Enabled {
		if prev.Enabled {
			b.reset()
			b.win.Hide()
		}
		return
	}
	if !prev.Enabled || prev.Opacity != p.Opacity {
		b.win.SetOpacity(float64(p.Opacity) / 100)
	}
	switch {
	case !prev.Enabled || prev.Size != p.Size || prev.Position != p.Position && b.place != p.Position:
		b.restore(p)
	case prev.HalfHide != p.HalfHide && !b.down:
		b.slide(!b.over && (b.panel == nil || !b.panel.active))
	}
}

func (b *ball) reset() {
	b.stopOpen()
	if b.panel != nil {
		b.panel.dismiss()
	}
	b.stopLeave()
	b.frame.Stop()
	b.down, b.dragging, b.over = false, false, false
}

func (b *ball) locate(p settings.Config) {
	ds := mygo.Screen.Displays()
	primary := mygo.Screen.PrimaryDisplay()
	b.place = resolvePosition(p.Position, p.Size, ds, primary)
	b.area = primary.WorkArea
	for _, d := range ds {
		if d.ID == b.place.DisplayID {
			b.area = d.WorkArea
			break
		}
	}
}

func (b *ball) restore(p settings.Config) {
	b.reset()
	b.bounds = mygo.Rectangle{}
	b.locate(p)
	b.paint(b.target(true))
	b.win.ShowInactive()
}

func (b *ball) target(hide bool) mygo.Point {
	p := mygo.Point{X: b.place.X, Y: b.place.Y}
	if hide && b.config.HalfHide {
		dx, dy := hiddenOffset(b.place.Edge, b.config.Size)
		p.X += dx
		p.Y += dy
	}
	return p
}

func (b *ball) paint(p mygo.Point) {
	b.at = p
	n := b.config.Size
	span := n + 2*ballMargin
	r := b.area
	x := max(r.X, min(p.X-ballMargin, r.X+r.Width-span))
	y := max(r.Y, min(p.Y-ballMargin, r.Y+r.Height-span))
	local := mygo.Rectangle{X: p.X - x, Y: p.Y - y, Width: n, Height: n}
	bounds := mygo.Rectangle{X: x, Y: y, Width: span, Height: span}
	if bounds != b.bounds {
		b.win.SetBounds(bounds)
		b.bounds = bounds
	}
	if local != b.local.Peek() {
		b.local.Set(local)
		b.win.SetInputRegion(circleRegion(local.X, local.Y, n, span, span))
	}
}

func (b *ball) slide(hide bool) {
	b.from, b.to = b.at, b.target(hide)
	b.elapsed = 0
	if b.from == b.to {
		b.frame.Stop()
		return
	}
	b.frame.Start()
}

func easeOut(t float64) float64 {
	x := 1 - min(1, max(0, t))
	return 1 - x*x*x
}

func (b *ball) step(f ui.Frame) bool {
	b.elapsed += f.Delta
	t := easeOut(float64(b.elapsed) / float64(slideDuration))
	lerp := func(a, z int) int { return a + int(math.Round(float64(z-a)*t)) }
	b.paint(mygo.Point{X: lerp(b.from.X, b.to.X), Y: lerp(b.from.Y, b.to.Y)})
	return b.elapsed < slideDuration
}

func (b *ball) stopLeave() {
	if b.cancelLeave != nil {
		b.cancelLeave()
		b.cancelLeave = nil
	}
}

func (b *ball) stopOpen() {
	if b.cancelOpen != nil {
		b.cancelOpen()
		b.cancelOpen = nil
	}
}

func (b *ball) scheduleOpen() {
	b.stopOpen()
	if b.panel == nil || b.panel.active {
		return
	}
	b.cancelOpen = b.host.After(150*time.Millisecond, func() {
		b.cancelOpen = nil
		if b.over && !b.down && b.config.Enabled {
			b.panel.show()
		}
	})
}

func (b *ball) hover(in bool) {
	b.stopOpen()
	b.over = in
	b.stopLeave()
	if !b.config.Enabled || b.down {
		return
	}
	if in {
		b.scheduleOpen()
		b.slide(false)
		return
	}
	b.leave()
}

func (b *ball) leave() {
	b.stopLeave()
	host := b.host
	if !b.config.Enabled && b.panel != nil {
		host = b.panel.host
	}
	b.cancelLeave = host.After(320*time.Millisecond, func() {
		b.cancelLeave = nil
		if b.down || b.over {
			return
		}
		if b.panel != nil {
			if b.panel.over {
				return
			}
			if b.panel.active {
				b.panel.hide()
				b.panel.reversing = true
				return
			}
		}
		if b.config.Enabled {
			b.slide(true)
		}
	})
}

// Pointer coordinates are relative to the moving native window. Keep the
// original grip in screen DIPs, including a press on a half-visible ball.
func (b *ball) pointer(e ui.PointerEvent) {
	if !b.config.Enabled || e.Button != 0 && e.Kind != ui.PointerCancel {
		return
	}
	r := b.win.Bounds()
	p := mygo.Point{X: r.X + int(math.Round(float64(e.Window.X))), Y: r.Y + int(math.Round(float64(e.Window.Y)))}
	if b.cursor != nil {
		p = b.cursor()
	}
	switch e.Kind {
	case ui.PointerPress:
		b.stopOpen()
		b.stopLeave()
		b.frame.Stop()
		b.down, b.dragging = true, false
		b.start, b.clicks = p, e.Clicks
		b.grip = mygo.Point{X: p.X - b.at.X, Y: p.Y - b.at.Y}
	case ui.PointerMove:
		if !b.down {
			return
		}
		dx, dy := p.X-b.start.X, p.Y-b.start.Y
		if !b.dragging && dx*dx+dy*dy < 25 {
			return
		}
		if !b.dragging && b.panel != nil {
			b.panel.hide()
		}
		b.dragging = true
		b.area = mygo.Screen.DisplayNearestPoint(p).WorkArea
		n := b.config.Size
		b.paint(mygo.Point{
			X: max(b.area.X, min(p.X-b.grip.X, b.area.X+b.area.Width-n)),
			Y: max(b.area.Y, min(p.Y-b.grip.Y, b.area.Y+b.area.Height-n)),
		})
	case ui.PointerRelease:
		if !b.down {
			return
		}
		b.down = false
		if b.dragging {
			b.dragging = false
			d := mygo.Screen.DisplayNearestPoint(p)
			b.area = d.WorkArea
			b.place = dockPosition(b.at.X, b.at.Y, b.config.Size, d)
			next := b.app.prefs.Peek()
			next.Position = b.place
			b.app.changeSettings(next)
			b.over = false
			b.slide(true)
			return
		}
		b.slide(!b.over)
		if b.clicks == 2 || e.Clicks == 2 {
			if b.panel != nil {
				b.panel.hide()
			}
			b.app.ShowMain()
		} else if b.over {
			b.scheduleOpen()
		}
	case ui.PointerCancel:
		if b.down {
			b.restore(b.config)
		}
	}
}
