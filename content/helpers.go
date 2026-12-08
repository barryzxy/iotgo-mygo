// Package content holds documentation and reading components.
package content

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// bindString mirrors host *string in a signal for text inputs.
func bindString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("content: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	return kit.Arrive(surface(), style.Transform{Y: c.Theme().Space(2)}, 0)
}

// surface is a card that leaves arrival to its caller.
func surface() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow(style.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}))
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// head is a card title row with an icon tile.
func head(mark, title string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
		tile(mark, style.Palette.Accent, t.Space(8))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
	})
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("content: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// avatar is a photo or initials circle units wide.
func avatar(name string, photo *ui.Bitmap, units float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(units * 0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return display.Avatar(name, photo).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// dot joins two meta texts with a drawn dot.
func dot() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}

// meta wraps short facts, each capped to the line.
func meta(parts ...string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(t.Space(1.5)), style.Align(style.Center))
	seen := row.LayoutBounds().W
	kit.Settle(row, []float32{seen}, func() []float32 { return []float32{row.LayoutBounds().W} })
	room := t.Space(40)
	if seen > 0 {
		room = seen
	}
	row.Children(func() {
		first := true
		for _, s := range parts {
			if s == "" {
				continue
			}
			if !first {
				dot()
			}
			first = false
			// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(s).Style(style.FontSize(t.Rem(0.74)), style.NoShrink(true), style.MaxWidth(room), style.SingleLine(true))
		}
	})
}

type highlighter struct {
	tok   editor.Tokenizer
	theme *editor.Theme
}

func newHighlighter(lang string) *highlighter {
	c := ui.Current()
	h := &highlighter{theme: editor.DefaultTheme(c.Theme())}
	if l := editor.LanguageNamed(lang); l != nil {
		h.tok = l.Tokenizer
	}
	return h
}

// line returns the spans of a line, tabs as spaces.
func (h *highlighter) line(state uint64, line string) ([]ui.Span, uint64) {
	if h.tok == nil {
		return []ui.Span{{Text: untab(line), Style: style.TextColor(h.theme.Text)}}, 0
	}
	toks, next := h.tok.Tokenize(line, state, nil)
	out := make([]ui.Span, 0, len(toks)+1)
	at := 0
	for _, tk := range toks {
		if tk.End > len(line) || tk.End <= at {
			continue
		}
		ink := h.theme.Tokens[tk.Kind].Color
		if ink.A == 0 {
			ink = h.theme.Text
		}
		out = append(out, ui.Span{Text: untab(line[at:tk.End]), Style: style.TextColor(ink)})
		at = tk.End
	}
	if at < len(line) {
		out = append(out, ui.Span{Text: untab(line[at:]), Style: style.TextColor(h.theme.Text)})
	}
	return out, next
}

func untab(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

// arc runs clockwise from a0 to a1 degrees.
func arc(cx, cy, r, a0, a1 float32) *ui.Path {
	var p ui.Path
	n := max(2, int(math.Abs(float64(a1-a0))/4))
	for i := 0; i <= n; i++ {
		a := float64(a0+(a1-a0)*float32(i)/float32(n)) * math.Pi / 180
		x, y := cx+r*float32(math.Sin(a)), cy-r*float32(math.Cos(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	return arc(cx, cy, r, 0, 360).Close()
}
