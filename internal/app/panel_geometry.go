package app

import (
	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
)

// Anchor to the fully visible ball. Revealing a docked ball must not
// change the point the pointer is travelling towards.
func panelBounds(place settings.Position, size int, area mygo.Rectangle, desiredHeight int) (mygo.Rectangle, string) {
	const gap = 6
	right, bottom := area.X+area.Width, area.Y+area.Height
	w := min(328, area.Width)
	h := min(max(130, desiredHeight), 460, area.Height)
	x, y := place.X+(size-w)/2, place.Y+(size-h)/2
	direction := "down"
	switch place.Edge {
	case "left":
		direction = "right"
		x = place.X + size + gap
		w = min(w, max(1, right-x))
	case "right":
		direction = "left"
		w = min(w, max(1, place.X-gap-area.X))
		x = place.X - gap - w
	default:
		above := place.Y - gap - area.Y
		below := bottom - (place.Y + size + gap)
		// If neither side fits, use the larger one and let the panel scroll.
		if place.Edge == "bottom" || (place.Edge == "" && below < h && above > below) {
			direction = "up"
			h = min(h, max(1, above))
			y = place.Y - gap - h
		} else {
			h = min(h, max(1, below))
			y = place.Y + size + gap
		}
	}
	return mygo.Rectangle{
		X: min(right-w, max(area.X, x)), Y: min(bottom-h, max(area.Y, y)),
		Width: w, Height: h,
	}, direction
}

// Stretch the circle's chords across the corners and fill the middle
// with a single rectangle. An empty, non-nil region passes every click.
func roundedRegion(w, h, radius int) []mygo.Rectangle {
	if w <= 0 || h <= 0 {
		return []mygo.Rectangle{}
	}
	r := max(0, min(radius, w/2, h/2))
	d := 2 * r
	rows := circleRegion(0, 0, d, d, d)
	for i := range rows {
		rows[i].Width += w - d
		if rows[i].Y >= r {
			rows[i].Y += h - d
		}
	}
	if h > d {
		rows = append(rows, mygo.Rectangle{Y: r, Width: w, Height: h - d})
	}
	return rows
}
