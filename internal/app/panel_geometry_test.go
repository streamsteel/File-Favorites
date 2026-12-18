package app

import (
	"testing"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
)

func TestPanelBounds(t *testing.T) {
	rect := func(x, y, w, h int) mygo.Rectangle {
		return mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
	}
	area := rect(-1200, 34, 1200, 800)
	for _, tc := range []struct {
		name       string
		area       mygo.Rectangle
		x, y, size int
		edge       string
		height     int
		want       mygo.Rectangle
		direction  string
	}{
		{"left", area, -1200, 200, 56, "left", 300, rect(-1138, 78, 328, 300), "right"},
		{"right near bottom", area, -56, 700, 56, "right", 300, rect(-390, 534, 328, 300), "left"},
		{"top", area, -650, 34, 56, "top", 460, rect(-786, 96, 328, 460), "down"},
		{"bottom near right", area, -80, 778, 56, "bottom", 460, rect(-328, 312, 328, 460), "up"},
		{"prefer below", area, -850, 225, 56, "", 280, rect(-986, 287, 328, 280), "down"},
		{"exact fit", area, -850, 530, 56, "", 242, rect(-986, 592, 328, 242), "down"},
		{"flip", area, -850, 531, 56, "", 242, rect(-986, 283, 328, 242), "up"},
		{"scroll above", area, -850, 431, 56, "", 460, rect(-986, 34, 328, 391), "up"},
		{"scroll below", area, -850, 360, 56, "", 460, rect(-986, 422, 328, 412), "down"},
		{"compact", rect(-16, 20, 312, 300), 44, 25, 56, "", 460, rect(-16, 87, 312, 233), "down"},
		{"large ball", area, -1200, 34, 72, "left", 500, rect(-1122, 34, 328, 460), "right"},
		{"small ball", area, -40, 34, 40, "right", 130, rect(-374, 34, 328, 130), "left"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := settings.Position{Placed: true, X: tc.x, Y: tc.y, Edge: tc.edge}
			r, dir := panelBounds(p, tc.size, tc.area, tc.height)
			if r != tc.want || dir != tc.direction {
				t.Fatalf("got %+v %s, want %+v %s", r, dir, tc.want, tc.direction)
			}
		})
	}
}

func TestRoundedRegion(t *testing.T) {
	for _, tc := range []struct{ w, h, radius int }{
		{328, 460, 20}, {328, 130, 18}, {39, 7, 20}, {9, 9, 0}, {2, 4, 6}, {0, 5, 1}, {6, 0, 2},
	} {
		w, h := tc.w, tc.h
		rows := roundedRegion(w, h, tc.radius)
		if rows == nil {
			t.Fatal("nil region would make transparent pixels clickable")
		}
		hit := make([]bool, w*h)
		for _, row := range rows {
			if row.X < 0 || row.Y < 0 || row.Width <= 0 || row.Height <= 0 || row.X+row.Width > w || row.Y+row.Height > h {
				t.Fatalf("region %+v extends past %+v", row, tc)
			}
			for y := row.Y; y < row.Y+row.Height; y++ {
				for x := row.X; x < row.X+row.Width; x++ {
					hit[y*w+x] = true
				}
			}
		}
		// Check every cell by its distance to the unrounded inner box.
		r := min(tc.radius, w/2, h/2)
		for i, got := range hit {
			x, y := i%w, i/w
			dx := max(0, 2*(r-min(x, w-1-x))-1)
			dy := max(0, 2*(r-min(y, h-1-y))-1)
			if got != (dx*dx+dy*dy <= 4*r*r) {
				t.Fatalf("region %+v, click (%d,%d) = %t", tc, x, y, got)
			}
		}
	}
}
