// Package theme holds the style of every element and the default theme.
package theme

import (
	"strconv"
	"strings"
)

// Element is a category of YAML syntax that gets its own style.
type Element int

const (
	Key Element = iota
	String
	Number
	Bool
	Null
	Comment
	BlockScalar
	Anchor
	Alias
	Tag
	Document
	Indicator
	Invalid

	elementCount
)

type colorKind uint8

const (
	noColor colorKind = iota
	basic
	indexed
)

// Color is a terminal color, or no color when zero.
type Color struct {
	kind colorKind
	n    uint8
}

// Basic is one of the 16 standard terminal colors: 0–7 normal, 8–15 bright.
func Basic(n uint8) Color { return Color{kind: basic, n: n} }

// Indexed is a color from the 256-color palette.
func Indexed(n uint8) Color { return Color{kind: indexed, n: n} }

var (
	Black     = Basic(0)
	Yellow    = Basic(3)
	Blue      = Basic(4)
	Magenta   = Basic(5)
	Cyan      = Basic(6)
	BrightRed = Basic(9)
)

func (c Color) params(background bool) string {
	switch c.kind {
	case basic:
		base := 30
		if c.n >= 8 {
			base = 90 - 8
		}
		if background {
			base += 10
		}
		return strconv.Itoa(base + int(c.n))
	case indexed:
		if background {
			return "48;5;" + strconv.Itoa(int(c.n))
		}
		return "38;5;" + strconv.Itoa(int(c.n))
	default:
		return ""
	}
}

// Style is how one element is drawn.
type Style struct {
	Fg, Bg                  Color
	Bold, Italic, Underline bool
}

// SGR returns the escape sequence that turns the style on, or "" for a style
// that changes nothing.
func (s Style) SGR() string {
	var params []string
	for _, attr := range []struct {
		on   bool
		code string
	}{{s.Bold, "1"}, {s.Italic, "3"}, {s.Underline, "4"}} {
		if attr.on {
			params = append(params, attr.code)
		}
	}
	if p := s.Fg.params(false); p != "" {
		params = append(params, p)
	}
	if p := s.Bg.params(true); p != "" {
		params = append(params, p)
	}
	if len(params) == 0 {
		return ""
	}
	return "\x1b[" + strings.Join(params, ";") + "m"
}

// Theme maps every element to its style.
type Theme [elementCount]Style

// Default is yeh's built-in theme, which keeps yh's colors.
func Default() Theme {
	var t Theme
	t[Key] = Style{Fg: BrightRed}
	t[String] = Style{Fg: Yellow}
	t[Number] = Style{Fg: Blue}
	t[Bool] = Style{Fg: Blue}
	t[Null] = Style{Fg: Blue}
	t[Comment] = Style{Fg: Indexed(245)}
	t[BlockScalar] = Style{Fg: Indexed(251)}
	t[Anchor] = Style{Fg: Cyan}
	t[Alias] = Style{Fg: Cyan}
	t[Tag] = Style{Fg: Magenta}
	t[Document] = Style{Fg: Indexed(240)}
	t[Invalid] = Style{Fg: Black, Bg: BrightRed}
	return t
}
