package app

import (
	"bytes"
	"fmt"
	"image/png"

	"github.com/egoist/mygo"
)

// Crop the star from the app artwork. A monochrome template follows the
// menu bar/taskbar independently of the theme chosen for the app.
func trayPNG() ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, ballStar.Image(32, 32, nil)); err != nil {
		return nil, fmt.Errorf("生成托盘图标失败：%w", err)
	}
	return buf.Bytes(), nil
}

func newTray(show, toggle, settings, quit func(), enabled func() bool) (*mygo.Tray, error) {
	icon, err := trayPNG()
	if err != nil {
		return nil, err
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "file-favorites",
		Icon:           icon,
		IconIsTemplate: true,
		ToolTip:        "File Favorites · 单击打开，右键显示菜单",
	})
	if err != nil {
		return nil, fmt.Errorf("创建托盘图标失败：%w", err)
	}
	tray.SetAccessibilityLabel("File Favorites 文件收藏夹")
	tray.OnClick(show)
	tray.OnRightClick(func() {
		// Leaving a menu attached would consume the next primary click.
		tray.SetMenu(trayMenu(show, toggle, settings, quit, enabled()))
		defer tray.SetMenu(nil)
		tray.PopUpMenu()
	})
	return tray, nil
}

func trayMenu(show, toggle, settings, quit func(), enabled bool) *mygo.Menu {
	action := func(label string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { fn() }}
	}
	label := "显示悬浮球"
	if enabled {
		label = "隐藏悬浮球"
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		action("打开主界面", show),
		action(label, toggle),
		action("打开设置", settings),
		mygo.Separator(),
		action("退出", quit),
	})
}
