package app

import (
	"math"
	"time"

	"github.com/streamsteel/File-Favorites/internal/model"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The grid sits in a second, tightly sized window. No full-screen surface
// or transparent bridge between the ball and panel intercepts clicks.
type quickPanel struct {
	ball           *ball
	win            *mygo.Window
	host           *ui.Context
	grid           panelGrid
	mounted        *ui.Signal[bool]
	active, over   bool
	reversing      bool
	frame          *ui.FrameLoop
	bounds         mygo.Rectangle
	direction      string
	from, progress float64
	elapsed        time.Duration
}

func (b *ball) startPanel() {
	p := &quickPanel{ball: b, mounted: ui.NewSignal(false)}
	b.panel = p
	p.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "快捷收藏", Width: 328, Height: 420,
		Panel: true, Frameless: true, Transparent: true, AlwaysOnTop: true, SkipTaskbar: true,
		DisableFocus: true, DisableResize: true, DisableShadow: true, Hidden: true,
		Vibrancy: mygo.VibrancyGlass, CornerRadius: 18, Content: ui.View(p.view),
	})
	p.win.SetActiveAppearance(true)
	p.win.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			p.hide()
		}
	})
}

func (p *quickPanel) view() {
	c := ui.Current()
	p.host = c
	c.SetThemes(lightTheme(), darkTheme())
	c.Root().Style(s.Background(s.Transparent))
	p.frame = ui.OnFrame(p.step)
	p.frame.Stop()
	ui.Watch(func() int {
		if !p.mounted.Get() {
			return 0
		}
		return panelHeight(p.ball.app.data.Get())
	}, func(h, _ int) {
		if p.active && h > 0 {
			p.layout(h)
			p.draw()
		}
	})
	vibrant := c.Vibrancy()
	ui.Column().Label("快捷收藏").Style(stretch, s.Overflow(s.Clip), s.Radius(18),
		s.Background(surface), s.When(vibrant.Get, s.Background(surface.Alpha(0.87))),
		s.BorderWidth(1), s.BorderColor(outline), s.TextColor(ink)).OnHover(p.hover).Children(func() {
		ui.Show(p.mounted, func() {
			p.grid.view(p.ball.app, p.open)
		})
	})
}

func (p *quickPanel) hover(in bool) {
	p.over = in
	if in && p.reversing {
		p.show()
	}
	if !p.active {
		return
	}
	if in {
		p.ball.stopLeave()
	} else if !p.ball.over {
		p.ball.leave()
	}
}

func (p *quickPanel) layout(h int) {
	b := p.ball
	p.bounds, p.direction = panelBounds(b.place, b.config.Size, b.area, h)
	p.win.SetInputRegion(roundedRegion(p.bounds.Width, p.bounds.Height, 18))
}

func (p *quickPanel) show() {
	b := p.ball
	if b.down || p.active {
		return
	}
	b.stopLeave()
	if b.config.Enabled {
		b.slide(false)
	}
	p.active, p.reversing = true, false
	p.layout(panelHeight(b.app.data.Peek()))
	p.mounted.Set(true)
	p.transition()
	p.draw()
	p.win.ShowInactive()
}

func (p *quickPanel) hide() {
	if !p.active {
		return
	}
	p.active, p.over, p.reversing = false, false, false
	p.transition()
	if !p.ball.down && !p.ball.over && p.ball.config.Enabled {
		p.ball.slide(true)
	}
}

func (p *quickPanel) dismiss() {
	p.active, p.over, p.reversing = false, false, false
	p.frame.Stop()
	p.progress = 0
	p.win.Hide()
	p.mounted.Set(false)
}

func (p *quickPanel) transition() {
	p.from = p.progress
	p.elapsed = 0
	p.frame.Start()
}

func (p *quickPanel) step(f ui.Frame) bool {
	p.elapsed += f.Delta
	to := 0.0
	if p.active {
		to = 1
	}
	p.progress = p.from + (to-p.from)*easeOut(float64(p.elapsed)/float64(slideDuration))
	if p.elapsed >= slideDuration && !p.active {
		p.dismiss()
		return false
	}
	p.draw()
	return p.elapsed < slideDuration
}

func (p *quickPanel) draw() {
	r := p.bounds
	// Slide out from the gap without covering the ball or crossing the
	// work area. The hit region moves with the native surface.
	delta := int(math.Round((1 - p.progress) * 6))
	switch p.direction {
	case "right":
		r.X -= delta
	case "left":
		r.X += delta
	case "down":
		r.Y -= delta
	case "up":
		r.Y += delta
	}
	area := p.ball.area
	r.X = max(area.X, min(r.X, area.X+area.Width-r.Width))
	r.Y = max(area.Y, min(r.Y, area.Y+area.Height-r.Height))
	p.win.SetBounds(r)
	p.win.SetOpacity(max(0.05, p.progress))
}

func (p *quickPanel) open(it model.Item) {
	if !p.active {
		return
	}
	a := p.ball.app
	a.host.Post(func() {
		if !p.active || a.ctx.Err() != nil {
			return
		}
		a.openFromPanel(it, func(message string) {
			if p.active {
				p.host.Post(func() { p.host.Toast(message) })
			} else {
				a.alert(message)
				a.ShowMain()
			}
		}, p.hide)
	})
}
