package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pair(light, dark string) s.Color { return s.LightDark(s.Hex(light), s.Hex(dark)) }

var (
	primary     = pair("#5054C9", "#BCC1FF")
	onPrimary   = pair("#FFFFFF", "#20216C")
	surface     = pair("#FFFFFF", "#13141B")
	drawer      = pair("#F3F4FB", "#1B1C26")
	tile        = pair("#F8F9FD", "#20222E")
	ink         = pair("#202333", "#F1F0F9")
	muted       = pair("#61667A", "#B9BED3")
	outline     = pair("#E2E5EF", "#363949")
	quiet       = pair("#EFF1F8", "#292B3A")
	secondary   = pair("#E0E4FF", "#353B70")
	onSecondary = pair("#31358D", "#E0E2FF")
	hover       = pair("#E9EDFA", "#303449")
	pressed     = pair("#D7DEF8", "#434A68")
	clear       = s.RGBA(0, 0, 0, 0)
	center      = s.Of(s.Align(s.Center), s.Justify(s.Center))
	row         = s.Of(s.Align(s.Center), s.Gap(8))
	stretch     = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	rounded     = s.Of(s.Height(40), s.Radius(20), s.Padding(0, 20), s.FontSize(14), s.FontWeight(s.Medium))
	flat        = s.Of(s.BorderWidth(0), s.Background(clear), s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed)), s.Cursor(s.CursorPointer))
	body        = s.Of(s.FontSize(14), s.LineHeight(1.5), s.TextColor(ink))
	caption     = s.Of(s.FontSize(12), s.TextColor(muted), s.SingleLine(true))
	dialogStyle = s.Of(s.Width(440), s.Gap(16), s.Padding(24), s.Radius(24), s.Background(surface))
	dialogTitle = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(ink))
)

func lightTheme() *ui.Theme {
	t := ui.LightTheme().WithAccent(s.Hex("#5054C9"))
	t.Background, t.Surface, t.Text, t.TextMuted, t.Border = s.Hex("#FFFFFF"), s.Hex("#F8F9FD"), s.Hex("#202333"), s.Hex("#61667A"), s.Hex("#E2E5EF")
	t.Radius, t.FontSize = 12, 14
	return t
}

func darkTheme() *ui.Theme {
	t := ui.DarkTheme().WithAccent(s.Hex("#BCC1FF"))
	t.Background, t.Surface, t.Text, t.TextMuted, t.Border = s.Hex("#13141B"), s.Hex("#20222E"), s.Hex("#F1F0F9"), s.Hex("#B9BED3"), s.Hex("#363949")
	t.Radius, t.FontSize = 12, 14
	return t
}
