package app

import (
	"math"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
)

// The saved position is always for the fully visible ball, in screen
// DIPs. A docked coordinate belongs to its edge even after a DPI change.
func resolvePosition(p settings.Position, size int, displays []mygo.Display, primary mygo.Display) settings.Position {
	if p.Placed {
		for _, d := range displays {
			r := d.WorkArea
			if d.ID != p.DisplayID || r.Width <= 0 || r.Height <= 0 {
				continue
			}
			inX := p.X < r.X+r.Width && p.X+size > r.X
			inY := p.Y < r.Y+r.Height && p.Y+size > r.Y
			if p.Edge == "left" || p.Edge == "right" {
				inX = true
			}
			if p.Edge == "top" || p.Edge == "bottom" {
				inY = true
			}
			if inX && inY {
				return fitBall(p, size, r)
			}
		}
	}
	r := primary.WorkArea
	return fitBall(settings.Position{
		Placed: true, DisplayID: primary.ID,
		X: r.X + r.Width - size - 20, Y: r.Y + (r.Height-size)/2,
	}, size, r)
}

func fitBall(p settings.Position, size int, r mygo.Rectangle) settings.Position {
	right, bottom := r.X+max(0, r.Width-size), r.Y+max(0, r.Height-size)
	p.X = min(right, max(r.X, p.X))
	p.Y = min(bottom, max(r.Y, p.Y))
	switch p.Edge {
	case "left":
		p.X = r.X
	case "right":
		p.X = right
	case "top":
		p.Y = r.Y
	case "bottom":
		p.Y = bottom
	}
	return p
}

// Choose the nearest work-area edge within 20 DIPs on release. A
// corner equidistant from two edges keeps the first one in this list.
func dockPosition(x, y, size int, d mygo.Display) settings.Position {
	r := d.WorkArea
	p := fitBall(settings.Position{Placed: true, DisplayID: d.ID, X: x, Y: y}, size, r)
	best := 21
	for _, edge := range []struct {
		name string
		gap  int
	}{
		{"left", p.X - r.X},
		{"right", r.X + r.Width - size - p.X},
		{"top", p.Y - r.Y},
		{"bottom", r.Y + r.Height - size - p.Y},
	} {
		if edge.gap < best {
			best = edge.gap
			p.Edge = edge.name
		}
	}
	return fitBall(p, size, r)
}

func hiddenOffset(edge string, size int) (int, int) {
	switch edge {
	case "left":
		return -size / 2, 0
	case "right":
		return size / 2, 0
	case "top":
		return 0, -size / 2
	case "bottom":
		return 0, size / 2
	}
	return 0, 0
}

// SetInputRegion uses rectangles in window DIPs. Keep only the cells
// whose centers fall in the visible circle. An empty region must be
// non-nil: nil would make the entire transparent window take clicks.
func circleRegion(x, y, size, width, height int) []mygo.Rectangle {
	start, end := max(0, y), min(height, y+size)
	rows := make([]mygo.Rectangle, 0, max(0, end-start))
	r := float64(size) / 2
	for row := start; row < end; row++ {
		dy := float64(row-y) + 0.5 - r
		inset := int(math.Ceil(r - math.Sqrt(r*r-dy*dy) - 0.5))
		left, right := max(0, x+inset), min(width, x+size-inset)
		if left < right {
			rows = append(rows, mygo.Rectangle{X: left, Y: row, Width: right - left, Height: 1})
		}
	}
	return rows
}
