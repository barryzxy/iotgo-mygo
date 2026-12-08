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

// watchBack reads the host's field on the frames right after assembly,
// storing what it finds in sig: a 1.0 view is made once, so a field
// the app wrote around the making still reaches every binding. The loop
// stops the first time a frame finds nothing new: holding one open just to
// look for writes nobody announced would never let the window idle.
func watchBack[T any](sig *ui.Signal[T], read func() T, same func(a, b T) bool) {
	ui.OnFrame(func(ui.Frame) bool {
		v := read()
		if same(sig.Peek(), v) {
			return false
		}
		sig.Set(v)
		return true
	})
}

// ptrValue mirrors host *T in a signal, writing back as the signal moves: the
// component owns the click, the host owns the field. What the app writes
// itself lands through watchBack, before the first frame settles.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("content: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	watchBack(sig, func() T { return *ptr }, func(a, b T) bool { return a == b })
	return sig
}

// ptrString mirrors host *string in a signal for text inputs and picks.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrInt mirrors host *int in a signal for indices.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	return kit.Arrive(surface(), style.Transform{Y: ui.Untrack(c.Theme).Space(2)}, 0)
}

// surface is a card that leaves arrival to its caller.
func surface() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}))
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// head is a card title row with an icon tile.
func head(mark, title string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
		tile(mark, style.Palette.Accent, t.Space(8))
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
	t := ui.Untrack(c.Theme)
	return display.Avatar(name, photo).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// dot joins two meta texts with a drawn dot.
func dot() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}

// meta wraps short facts, each capped to the line.
func meta(parts ...string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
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
	h := &highlighter{theme: editor.DefaultTheme(ui.Untrack(c.Theme))}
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
