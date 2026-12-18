package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/streamsteel/File-Favorites/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// All artwork is bundled geometry. No icon reads data from a favorite.
func artwork(viewBox, body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + viewBox + `">` + body + `</svg>`))
}

func lineIcon(d string) *ui.SVG {
	return artwork("24 24", `<path d="`+d+`" fill="none" stroke="#000" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"/>`)
}

func icon(src *ui.SVG, size int) {
	ui.Icon(src).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

const starPath = "M32 18 L36.3 26.5 L46 28 L39 34.7 L40.6 44.5 L32 39.9 L23.4 44.5 L25 34.7 L18 28 L27.7 26.5 Z"

var (
	plusIcon     = lineIcon("M12 5v14 M5 12h14")
	downIcon     = lineIcon("M6 9l6 6 6-6")
	refreshIcon  = lineIcon("M20 10A8.2 8.2 0 1 0 18.4 17 M20 4v6h-6")
	menuIcon     = artwork("24 24", `<circle cx="5" cy="12" r="1.8"/><circle cx="12" cy="12" r="1.8"/><circle cx="19" cy="12" r="1.8"/>`)
	sortIcon     = lineIcon("M3 6h12 M3 11h9 M3 16h5 M17 11v9 M14 17l3 3 3-3")
	allIcon      = lineIcon("M5 5Q5 3 7 3H17Q19 3 19 5V21L12 16.7L5 21Z M9 8h6")
	trayIcon     = lineIcon("M3 13L6.6 5H17.4L21 13V19H3Z M3 13h5l1.5 2.5h5L16 13h5")
	groupIcon    = lineIcon("M2.5 7V5.5Q2.5 4 4 4h6l2.5 3H20Q21.5 7 21.5 8.5V18Q21.5 20 19.5 20H4.5Q2.5 20 2.5 18Z")
	newGroupIcon = lineIcon("M2.5 7V5.5Q2.5 4 4 4h6l2.5 3H20Q21.5 7 21.5 8.5V18Q21.5 20 19.5 20H4.5Q2.5 20 2.5 18Z M12 10v7 M8.5 13.5h7")
	brand        = artwork("64 64", `<rect width="64" height="64" rx="18" fill="#5054C9"/><path d="M10 20Q10 16 14 16H27L33 22H50Q54 22 54 26V45Q54 49 50 49H14Q10 49 10 45Z" fill="#B9C5FF"/><rect x="10" y="24" width="44" height="26" rx="5" fill="#FFF"/><path d="`+starPath+`" transform="translate(9 13) scale(.72)" fill="#5054C9"/>`)
	folderArt    = artwork("64 64", `<path d="M3 17Q3 11 9 11H24Q26 11 28 13L33 18H55Q61 18 61 24V48Q61 54 55 54H9Q3 54 3 48Z" fill="#CF8A21"/><rect x="9" y="21" width="46" height="22" rx="3" fill="#FFF0CB"/><rect x="3" y="25" width="58" height="30" rx="5" fill="#FFBF4C"/><path d="M10 31H54" stroke="#FFDC80" stroke-width="2" stroke-linecap="round"/>`)
	emptyArt     = artwork("200 144", `
  <ellipse cx="98" cy="126" rx="72" ry="6" fill="#CCD4FF" opacity="0.5"/>
  <circle cx="100" cy="72" r="64" fill="#DDE2FF" opacity="0.5"/>
  <path d="M42 50Q42 42 50 42H79L89 52H148Q156 52 156 60V111H42Z" fill="#545AD3"/>
  <path d="M62 42L115 21L138 89L83 102Z" fill="#BCC6FF"/>
  <path d="M77 29L134 37L126 102L69 95Z" fill="#FFFFFF"/>
  <path d="M88 44l32 5M87 54l24 4" stroke="#B4B9ED" stroke-width="4" stroke-linecap="round"/>
  <path d="M35 72Q34 65 42 65H158Q166 65 165 72L158 116Q157 123 150 123H50Q43 123 42 116Z" fill="#858CF2"/>
  <path d="`+starPath+`" fill="#FFFFFF" transform="translate(62 56) scale(1.18)"/>
  <path d="M164 22v16M156 30h16M27 45v10M22 50h10" stroke="#E7AA39" stroke-width="3.6" stroke-linecap="round"/>
  <circle cx="182" cy="89" r="4" fill="#ABB4FF"/><circle cx="16" cy="87" r="3.2" fill="#ABB4FF"/>`)
)

type paper struct {
	art   *ui.SVG
	color s.Color
}

func page(fill, fold, tag string) paper {
	return paper{artwork("64 64", fmt.Sprintf(`<path d="M15 9Q15 3 21 3H39L54 18V55Q54 61 48 61H21Q15 61 15 55Z" fill="%s"/><path d="M39 3V13Q39 18 44 18H54Z" fill="%s"/><path d="M23 25H45M23 31H37" stroke="%s" stroke-width="2.4" stroke-linecap="round"/>`, fill, fold, fold)), s.Hex(tag)}
}

var (
	red    = page("#FFDCD9", "#F89590", "#CE4246")
	blue   = page("#D8E8FF", "#81AFFF", "#336DCD")
	green  = page("#CFF1E3", "#6BCBA5", "#11855C")
	purple = page("#E8E1FF", "#B2A1F5", "#7355C9")
	orange = page("#FFE2C5", "#FFAD73", "#BB561A")
	gray   = page("#DFE3EE", "#A2ABC1", "#5B6782")
)

func document(kind string) paper {
	switch kind {
	case "PDF":
		return red
	case "DOC", "DOCX", "TXT", "MD", "RTF", "PAGES":
		return blue
	case "XLS", "XLSX", "CSV", "NUMBERS", "JSON", "GO":
		return green
	case "PPT", "PPTX", "KEY", "ZIP", "RAR", "7Z", "TAR", "GZ":
		return orange
	case "JPG", "JPEG", "WEBP", "PNG", "SVG", "PSD", "GIF", "MOV", "MP4", "MP3", "WAV", "FIG":
		return purple
	default:
		return gray
	}
}

func fileIcon(it model.Item, missing bool) {
	if it.IsDir && !missing {
		ui.Image(folderArt).Style(s.Width(64), s.Height(64))
		return
	}
	kind := it.Kind()
	p := document(kind)
	if missing {
		p = gray
	}
	if it.IsDir {
		kind = "DIR"
	} else if kind == "文件" {
		kind = "FILE"
	}
	if kind == "COMMAND" {
		kind = "CMD"
	}
	if utf8.RuneCountInString(kind) > 5 {
		kind = string([]rune(kind)[:5])
	}
	ui.Box().Style(s.Width(64), s.Height(64)).Children(func() {
		ui.Image(p.art).Style(stretch)
		ui.Text(strings.ToUpper(kind)).Style(s.Position(s.Absolute), s.Bottom(10), s.Left(4), s.Background(p.color), s.TextColor(s.Hex("#FFFFFF")), s.FontWeight(s.Bold), s.FontSize(10), s.Padding(3, 5), s.Radius(4), s.MaxWidth(56), s.SingleLine(true))
	})
}
