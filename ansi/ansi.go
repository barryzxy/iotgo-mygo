// Package ansi parses ANSI escape sequences into styled text runs.
package ansi

import "github.com/egoist/mygo/style"

// Style is the drawing style carried by one Run.
type Style struct {
	// Zero alpha in FG or BG means the terminal default.
	FG, BG  style.Color
	Bold    bool
	Faint   bool
	Italic  bool
	Under   bool
	Reverse bool
	Strike  bool
}

// Run is a stretch of text sharing one Style.
type Run struct {
	Text  string
	Style Style
}

// Palette maps the 256 ANSI color indexes to colors.
type Palette [256]style.Color

// Default returns the standard xterm 256-color palette.
func Default() Palette {
	var p Palette
	base := [16]style.Color{
		style.RGB(0, 0, 0), style.RGB(205, 0, 0), style.RGB(0, 205, 0), style.RGB(205, 205, 0),
		style.RGB(0, 0, 238), style.RGB(205, 0, 205), style.RGB(0, 205, 205), style.RGB(229, 229, 229),
		style.RGB(127, 127, 127), style.RGB(255, 0, 0), style.RGB(0, 255, 0), style.RGB(255, 255, 0),
		style.RGB(92, 92, 255), style.RGB(255, 0, 255), style.RGB(0, 255, 255), style.RGB(255, 255, 255),
	}
	cube := [6]uint8{0, 95, 135, 175, 215, 255}
	for i := range base {
		p[i] = base[i]
	}
	for i := range 216 {
		p[16+i] = style.RGB(cube[i/36], cube[(i/6)%6], cube[i%6])
	}
	for i := range 24 {
		v := uint8(8 + i*10)
		p[232+i] = style.RGB(v, v, v)
	}
	return p
}

// Parse turns one stream of ANSI text into styled runs.
func Parse(s string, pal Palette) []Run {
	b := []byte(s)
	var runs []Run
	st := Style{}
	start, i := 0, 0
	flush := func(end int) {
		if end > start {
			runs = append(runs, Run{string(b[start:end]), st})
		}
	}
	for i < len(b) {
		if b[i] != 0x1b {
			i++
			continue
		}
		flush(i)
		next, ns := seq(b, i, st, pal)
		st = ns
		start, i = next, next
	}
	flush(len(b))
	return runs
}

// seq parses the escape sequence starting at index i.
func seq(b []byte, i int, st Style, pal Palette) (int, Style) {
	j := i + 1
	if j >= len(b) {
		return j, st
	}
	switch b[j] {
	case '[':
		return csi(b, j+1, st, pal)
	case ']':
		return osc(b, j+1, st)
	case '(', ')':
		if j+1 < len(b) {
			return j + 2, st
		}
		return j, st
	default:
		return j + 1, st
	}
}

// csi parses a control sequence, applying SGR only.
func csi(b []byte, k int, st Style, pal Palette) (int, Style) {
	e := k
	for e < len(b) && !(b[e] >= 0x40 && b[e] <= 0x7e) {
		e++
	}
	if e >= len(b) {
		return len(b), st
	}
	if b[e] == 'm' {
		st = sgr(b[k:e], st, pal)
	}
	return e + 1, st
}

// osc skips an operating-system command to its terminator.
func osc(b []byte, k int, st Style) (int, Style) {
	for i := k; i < len(b); i++ {
		if b[i] == 0x07 {
			return i + 1, st
		}
		if b[i] == 0x1b && i+1 < len(b) && b[i+1] == '\\' {
			return i + 2, st
		}
	}
	return len(b), st
}

// sgr applies graphic-rendition params to a style.
func sgr(params []byte, st Style, pal Palette) Style {
	ns := nums(params)
	out := st
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		switch {
		case n == 0:
			out = Style{}
		case n == 1:
			out.Bold = true
		case n == 2:
			out.Faint = true
		case n == 3:
			out.Italic = true
		case n == 4:
			out.Under = true
		case n == 7:
			out.Reverse = true
		case n == 9:
			out.Strike = true
		case n == 22:
			out.Bold, out.Faint = false, false
		case n == 23:
			out.Italic = false
		case n == 24:
			out.Under = false
		case n == 27:
			out.Reverse = false
		case n == 29:
			out.Strike = false
		case n >= 30 && n <= 37:
			out.FG = pal[n-30]
		case n == 39:
			out.FG = style.Color{}
		case n >= 40 && n <= 47:
			out.BG = pal[n-40]
		case n == 49:
			out.BG = style.Color{}
		case n >= 90 && n <= 97:
			out.FG = pal[n-90+8]
		case n >= 100 && n <= 107:
			out.BG = pal[n-100+8]
		case n == 38 || n == 48:
			col, adv := extColor(ns[i:], pal)
			if n == 38 {
				out.FG = col
			} else {
				out.BG = col
			}
			i += adv
		}
	}
	return out
}

// extColor reads an extended color, returning its width.
func extColor(ns []int, pal Palette) (style.Color, int) {
	if len(ns) < 2 {
		return style.Color{}, len(ns) - 1
	}
	switch ns[1] {
	case 5:
		if len(ns) < 3 {
			return style.Color{}, len(ns) - 1
		}
		if ns[2] < 0 || ns[2] >= 256 {
			return style.Color{}, 2
		}
		return pal[ns[2]], 2
	case 2:
		if len(ns) < 5 {
			return style.Color{}, len(ns) - 1
		}
		return style.RGB(clamp(ns[2]), clamp(ns[3]), clamp(ns[4])), 4
	}
	return style.Color{}, len(ns) - 1
}

// nums splits CSI parameters into integers.
func nums(b []byte) []int {
	var out []int
	cur := 0
	for _, c := range b {
		switch {
		case c == ';':
			out = append(out, cur)
			cur = 0
		case c >= '0' && c <= '9':
			cur = cur*10 + int(c-'0')
		}
	}
	return append(out, cur)
}

// clamp fits an integer into a byte.
func clamp(v int) uint8 {
	switch {
	case v < 0:
		return 0
	case v > 255:
		return 255
	}
	return uint8(v)
}
