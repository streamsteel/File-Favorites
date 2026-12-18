// Package settings holds desktop preferences independently of the catalog.
package settings

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	Version    = 1
	MinSize    = 40
	MaxSize    = 72
	MinOpacity = 40
	MaxOpacity = 100
)

// Position uses the top-left of the fully visible ball in screen DIPs.
// A secondary display can have negative coordinates.
type Position struct {
	Placed    bool   `json:"placed"`
	DisplayID int64  `json:"displayId"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Edge      string `json:"edge"`
}

type Config struct {
	Version     int      `json:"version"`
	Enabled     bool     `json:"enabled"`
	Theme       string   `json:"theme"`
	Login       bool     `json:"login"`
	CloseToTray bool     `json:"closeToTray"`
	Shortcut    string   `json:"shortcut"`
	Size        int      `json:"size"`
	Opacity     int      `json:"opacity"`
	HalfHide    bool     `json:"halfHide"`
	Position    Position `json:"position"`
}

func Default() Config {
	return Config{
		Version: Version, Enabled: true, Theme: "system", CloseToTray: true,
		Shortcut: "CmdOrCtrl+Alt+F", Size: 56, Opacity: 100, HalfHide: true,
	}
}

func (c Config) Validate() error {
	if c.Version != Version {
		return fmt.Errorf("不支持设置版本 %d，需要版本 %d", c.Version, Version)
	}
	switch c.Theme {
	case "system", "light", "dark":
	default:
		return errors.New("主题应为 system、light 或 dark")
	}
	if c.Size < MinSize || c.Size > MaxSize {
		return fmt.Errorf("悬浮球直径应为 %d 到 %d", MinSize, MaxSize)
	}
	if c.Opacity < MinOpacity || c.Opacity > MaxOpacity {
		return fmt.Errorf("悬浮球不透明度应为 %d%% 到 %d%%", MinOpacity, MaxOpacity)
	}
	if !utf8.ValidString(c.Shortcut) || utf8.RuneCountInString(c.Shortcut) > 128 ||
		strings.IndexFunc(c.Shortcut, unicode.IsControl) >= 0 {
		return errors.New("请使用不含控制字符、长度不超过 128 个字符的快捷键，或留空禁用")
	}
	p := c.Position
	switch p.Edge {
	case "", "left", "right", "top", "bottom":
	default:
		return errors.New("吸附边缘应为 left、right、top、bottom 或空字符串")
	}
	if p.X < math.MinInt32 || p.X > math.MaxInt32 || p.Y < math.MinInt32 || p.Y > math.MaxInt32 {
		return errors.New("悬浮球坐标超出范围，请重置位置")
	}
	return nil
}
