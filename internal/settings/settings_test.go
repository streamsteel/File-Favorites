package settings

import (
	"strings"
	"testing"
)

func TestDefault(t *testing.T) {
	want := Config{
		Version: 1, Enabled: true, Theme: "system", CloseToTray: true,
		Shortcut: "CmdOrCtrl+Alt+F", Size: 56, Opacity: 100, HalfHide: true,
	}
	if got := Default(); got != want || got.Validate() != nil {
		t.Fatalf("defaults = %+v", got)
	}
}

func TestValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Config)
		ok   bool
	}{
		{"light", func(c *Config) { c.Theme = "light" }, true},
		{"dark", func(c *Config) { c.Theme = "dark" }, true},
		{"small", func(c *Config) { c.Size, c.Opacity = 40, 40 }, true},
		{"large", func(c *Config) { c.Size, c.Opacity = 72, 100 }, true},
		{"no shortcut", func(c *Config) { c.Shortcut = "" }, true},
		{"version", func(c *Config) { c.Version = 2 }, false},
		{"theme", func(c *Config) { c.Theme = "auto" }, false},
		{"too small", func(c *Config) { c.Size = 39 }, false},
		{"too large", func(c *Config) { c.Size = 73 }, false},
		{"too faint", func(c *Config) { c.Opacity = 39 }, false},
		{"opacity", func(c *Config) { c.Opacity = 101 }, false},
		{"control", func(c *Config) { c.Shortcut = "Ctrl+\nF" }, false},
		{"long", func(c *Config) { c.Shortcut = strings.Repeat("F", 129) }, false},
		{"bad utf8", func(c *Config) { c.Shortcut = "\xff" }, false},
		{"edge", func(c *Config) { c.Position.Edge = "north" }, false},
		{"overflow", func(c *Config) { c.Position.X = int(^uint(0) >> 1) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Default()
			tc.edit(&c)
			if err := c.Validate(); (err == nil) != tc.ok {
				t.Fatalf("Validate(%+v) = %v", c, err)
			}
		})
	}
	for _, edge := range []string{"", "left", "top", "right", "bottom"} {
		c := Default()
		c.Position = Position{Placed: true, DisplayID: 1 << 40, X: -250, Y: -980, Edge: edge}
		if err := c.Validate(); err != nil {
			t.Fatalf("position %+v: %v", c.Position, err)
		}
	}
}
