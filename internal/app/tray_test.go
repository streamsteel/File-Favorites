package app

import (
	"bytes"
	"image"
	"image/png"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
)

func TestTrayIcon(t *testing.T) {
	data, err := trayPNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 32, 32) {
		t.Fatal(img.Bounds())
	}
	for _, p := range []struct {
		x, y  int
		alpha uint32
	}{
		{16, 16, 0xffff}, {0, 0, 0}, {31, 31, 0}, {16, 30, 0},
	} {
		r, g, b, a := img.At(p.x, p.y).RGBA()
		if r|g|b != 0 || a != p.alpha {
			t.Fatalf("template at %d,%d = %d,%d,%d,%d", p.x, p.y, r, g, b, a)
		}
	}
}

func TestTrayMenu(t *testing.T) {
	apptest.Reset()
	testConfig(t)
	var actions []string
	on := true
	show := func() { actions = append(actions, "show") }
	toggle := func() { actions = append(actions, "toggle"); on = !on }
	settings := func() { actions = append(actions, "settings") }
	quit := func() { actions = append(actions, "quit") }
	tray, err := newTray(show, toggle, settings, quit, func() bool { return on })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tray.Destroy)
	if !tray.Visible() {
		t.Fatal("tray hidden on creation")
	}
	for _, toggleLabel := range []string{"隐藏悬浮球", "显示悬浮球"} {
		menu := trayMenu(show, toggle, settings, quit, on)
		tray.SetMenu(menu)
		tray.PopUpMenu()
		tray.SetMenu(nil)
		actions = nil
		var labels []string
		for _, item := range menu.Items() {
			if item.Type != mygo.MenuItemSeparator {
				labels = append(labels, item.Label)
				item.Click(item, nil)
			}
		}
		if !slices.Equal(labels, []string{"打开主界面", toggleLabel, "打开设置", "退出"}) ||
			!slices.Equal(actions, []string{"show", "toggle", "settings", "quit"}) {
			t.Fatalf("labels = %v, actions = %v", labels, actions)
		}
	}
	tray.Destroy()
	if tray.Visible() {
		t.Fatal("tray still visible after quit")
	}
}
