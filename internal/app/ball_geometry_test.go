package app

import (
	"testing"

	"github.com/streamsteel/File-Favorites/internal/settings"

	"github.com/egoist/mygo"
)

func TestResolvePosition(t *testing.T) {
	main := mygo.Display{ID: 1, Primary: true, ScaleFactor: 2,
		WorkArea: mygo.Rectangle{X: 24, Y: 32, Width: 1200, Height: 800}}
	side := mygo.Display{ID: 1 << 40, ScaleFactor: 1.25,
		WorkArea: mygo.Rectangle{X: -1000, Y: -160, Width: 1000, Height: 900}}
	displays := []mygo.Display{main, side}
	pos := func(x, y int, edge string) settings.Position {
		return settings.Position{Placed: true, DisplayID: side.ID, X: x, Y: y, Edge: edge}
	}
	fallback := settings.Position{Placed: true, DisplayID: main.ID, X: 1148, Y: 404}
	for _, tc := range []struct {
		name string
		p    settings.Position
		size int
		want settings.Position
	}{
		{"first run", settings.Position{}, 56, fallback},
		{"signed DIPs", pos(-840, -100, ""), 56, pos(-840, -100, "")},
		{"display removed", settings.Position{Placed: true, DisplayID: 3, X: 72, Y: 62}, 56, fallback},
		{"off screen", pos(-1100, 56, ""), 56, fallback},
		{"touching outside", pos(0, 56, ""), 56, fallback},
		{"lost on change", pos(-56, 850, "right"), 56, fallback},
		{"partially visible", pos(-1010, 730, ""), 56, pos(-1000, 684, "")},
		{"larger ball", pos(-56, 680, "right"), 72, pos(-72, 668, "right")},
		{"smaller ball", pos(-200, 684, "bottom"), 40, pos(-200, 700, "bottom")},
		{"new work area", pos(-760, -196, "top"), 56, pos(-760, -160, "top")},
		{"moved edge", pos(-1350, 80, "left"), 56, pos(-1000, 80, "left")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := resolvePosition(tc.p, tc.size, displays, main)
			if got != tc.want {
				t.Fatalf("restored %+v, want %+v", got, tc.want)
			}
			if again := resolvePosition(got, tc.size, displays, main); again != got {
				t.Fatalf("restore changed position again to %+v", again)
			}
		})
	}
}

func TestDockPosition(t *testing.T) {
	d := mygo.Display{ID: 2, WorkArea: mygo.Rectangle{X: -960, Y: 30, Width: 960, Height: 710}}
	for _, tc := range []struct {
		name         string
		x, y         int
		wantX, wantY int
		edge         string
		dx, dy       int
	}{
		{"threshold", -940, 110, -960, 110, "left", -28, 0},
		{"free", -939, 110, -939, 110, "", 0, 0},
		{"vertical seam", -20, 100, -56, 100, "right", 28, 0},
		{"menu bar", -300, 5, -300, 30, "top", 0, -28},
		{"taskbar", -300, 675, -300, 684, "bottom", 0, 28},
		{"closest", -950, 34, -950, 30, "top", 0, -28},
		{"corner", -960, 30, -960, 30, "left", -28, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := dockPosition(tc.x, tc.y, 56, d)
			want := settings.Position{Placed: true, DisplayID: d.ID, X: tc.wantX, Y: tc.wantY, Edge: tc.edge}
			if p != want {
				t.Fatalf("docked %+v, want %+v", p, want)
			}
			if x, y := hiddenOffset(p.Edge, 56); x != tc.dx || y != tc.dy {
				t.Fatalf("hidden offset (%d,%d), want (%d,%d)", x, y, tc.dx, tc.dy)
			}
		})
	}
}

func TestCircleRegion(t *testing.T) {
	for size := settings.MinSize; size <= settings.MaxSize; size++ {
		for _, edge := range []string{"", "left", "right", "top", "bottom"} {
			x, y := hiddenOffset(edge, size)
			hit := make([]bool, size*size)
			for _, r := range circleRegion(x, y, size, size, size) {
				if r.X < 0 || r.Y < 0 || r.X+r.Width > size || r.Y >= size || r.Width <= 0 || r.Height != 1 {
					t.Fatalf("unclipped row %+v", r)
				}
				for i := r.X; i < r.X+r.Width; i++ {
					hit[r.Y*size+i] = true
				}
			}
			// Double the coordinates so DIP cell centers are integers.
			for i, inside := range hit {
				u, v := i%size, i/size
				dx, dy := 2*(u-x)+1-size, 2*(v-y)+1-size
				if inside != (dx*dx+dy*dy <= size*size) {
					t.Fatalf("%d %s at (%d,%d): hit = %t", size, edge, u, v, inside)
				}
			}
		}
	}
	for _, x := range []int{-56, 56} {
		if got := circleRegion(x, 0, 56, 56, 56); got == nil || len(got) != 0 {
			t.Fatalf("invisible ball must pass all input through, got %#v", got)
		}
	}
}
