// Package dashboard holds analytics components.
package dashboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Point is one value in a series.
type Point struct {
	Label string
	Value float64
}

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

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func progress(value float64, color style.Color) ui.Element {
	c := ui.Current()
	if value < 0 || value > 1 || !finite(value) {
		panic("dashboard: progress must be in [0,1]")
	}
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover))
	share := float32(value)
	// 补间只在装配期建一次，取当前值放到 Draw 里：那里 .Get() 才会订阅并索帧。
	w := ui.AnimateTo(func() float32 { return share }, ui.Smooth)
	tint := ui.AnimateColorTo(func() style.Color { return color }, ui.Snappy)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if now := w.Get(); now > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*now), H: r.H}, tint.Get(), 999)
		}
	}))
	return bar
}

// series draws an animated line over a soft area.
func series(who string, points []Point, ink style.Color) ui.Element {
	c := ui.Current()
	if len(points) < 2 {
		panic(fmt.Sprintf("dashboard: %s needs two points", who))
	}
	lo, hi := points[0].Value, points[0].Value
	for _, point := range points {
		if !finite(point.Value) {
			panic(fmt.Sprintf("dashboard: %s value at %q must be finite", who, point.Label))
		}
		lo, hi = min(lo, point.Value), max(hi, point.Value)
	}
	span := hi - lo
	if !finite(span) {
		panic(fmt.Sprintf("dashboard: %s range overflows", who))
	}
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(16)))
	// 入场按时间基推进：Draw 不再是每帧重跑，补间值也不会自己把画索回来。
	draw := kit.Ramp(800*time.Millisecond, ui.EaseOut)
	ys := make([]*ui.Animated, len(points))
	for i, point := range points {
		y := float32(0.5)
		if span > 0 {
			y = float32((point.Value - lo) / span)
		}
		target := y
		ys[i] = ui.AnimateTo(func() float32 { return target }, ui.Smooth)
	}
	tint := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy)
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		// 折线高度与颜色都要在 Draw 里取值：那里 .Get() 才订阅，线才会跟着变。
		inkNow := tint.Get()
		pad := t.Space(1)
		at := func(i int) (float32, float32) {
			return r.X + pad + (r.W-2*pad)*float32(i)/float32(len(ys)-1), r.Y + pad + (r.H-2*pad)*(1-ys[i].Get())
		}
		var line, area ui.Path
		x0, _ := at(0)
		xn, yn := at(len(ys) - 1)
		area.MoveTo(x0, r.Y+r.H)
		for i := range ys {
			x, y := at(i)
			if i == 0 {
				line.MoveTo(x, y)
			} else {
				line.LineTo(x, y)
			}
			area.LineTo(x, y)
		}
		area.LineTo(xn, r.Y+r.H).Close()
		d := draw(p)
		p.FillPath(&area, inkNow.Alpha(0.12*d))
		p.StrokePath(line.Trim(0, d), t.Space(0.5), inkNow)
		if d >= 1 {
			d := t.Space(2)
			p.Fill(ui.Rect{X: xn - d/2, Y: yn - d/2, W: d, H: d}, inkNow, 999)
		}
	}))
	return box
}

// statusInk colors a health state.
func statusInk(t *ui.Theme, s Status) style.Color {
	return [...]style.Color{t.Success, t.Warning, t.Danger}[s]
}

// statusGlyph is a health state's icon.
func statusGlyph(s Status) string {
	return [...]string{"circle-check", "triangle-alert", "circle-x"}[s]
}

// deltaChip tints a signed change by its leading sign.
func deltaChip(text string) ui.Element {
	ink, glyph := style.Palette.TextMuted, "minus"
	switch {
	case strings.HasPrefix(text, "+"):
		ink, glyph = style.Palette.Success, "trending-up"
	case falling(text):
		ink, glyph = style.Palette.Danger, "trending-down"
	}
	return tone(text, ink, glyph)
}

// tone is a tinted pill with an icon and number.
func tone(text string, ink style.Color, glyph string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	pill := ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(theme.InsetChip.Pad()), style.Radius(999))
	pill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get))
	return pill.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(12), style.Height(12)).ContentTransition(ui.ContentTransition{})
		kit.Numeric(text).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

// falling reports a change written with a minus sign.
func falling(text string) bool { return strings.HasPrefix(text, "-") || strings.HasPrefix(text, "−") }

// palette is the i-th category color from the theme.
func palette(t *ui.Theme, i int) style.Color {
	inks := [...]style.Color{t.Accent, t.Success, t.Warning, t.Danger, t.Accent.Mix(t.Success, 0.5), t.Warning.Mix(t.Danger, 0.5)}
	return inks[(i%len(inks)+len(inks))%len(inks)]
}

// number formats an int or float with the locale's grouping.
func number(v any) string {
	c := ui.Current()
	// 1.0 的 Region() 是 Reader：装配期取一次用 Peek，别在视图体里订阅。
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), v, i18n.NumberOptions{Integer: true})
}

// moneyText writes an amount as typography.Money shows it.
func moneyText(v float64, currency string) string {
	c := ui.Current()
	return currency + " " + i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), v, i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
}

// tile is a rounded square holding a tinted icon.
func tile(glyph string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)) })
}

// unique panics unless names are set and distinct.
func unique(component string, names []string) {
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("dashboard: %s name %q must be unique and not empty", component, n))
		}
		seen[n] = true
	}
}

// card is the shared widget surface that arrives once.
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// ptrBool mirrors a host bool in a signal: the widget binds the signal and the
// host's field follows it, so a click redraws the view instead of leaving it
// as it was assembled.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("dashboard: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrString is ptrBool for text.
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("dashboard: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrInt is ptrBool for an index or a count.
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("dashboard: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}
