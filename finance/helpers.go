// Package finance holds money and market components.
package finance

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func moneyText(value float64, currency string) string {
	c := ui.Current()
	if currency == "" || !finite(value) {
		panic("finance: invalid money")
	}
	o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
	// 装配期只取一次：区域在窗口打开前就定了，Peek 说明「这里不需要跟着变」。
	return currency + " " + i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), value, o)
}

// ptrBool mirrors a host bool in a signal: the switch binds the signal and
// the host's field follows it, so a click shows without a rerun.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("finance: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrString is ptrBool for text, as a text field or a search box binds it.
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("finance: nil string state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ string) { *ptr = v })
	return sig
}

// ptrInt is ptrBool for an index or a count.
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("finance: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrFloat64 is ptrBool for a number a slider or a stepper moves.
func ptrFloat64(ptr *float64) *ui.Signal[float64] {
	if ptr == nil {
		panic("finance: nil float state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ float64) { *ptr = v })
	return sig
}

func money(value float64, currency string) ui.Element {
	if currency == "" || !finite(value) {
		panic(fmt.Sprintf("finance: invalid money %v", value))
	}
	return typography.Money(value, currency)
}

// tile is a rounded square holding a tinted icon.
func tile(glyph string, ink style.Color) ui.Element {
	return tintTile(glyph, func() style.Color { return ink })
}

// tintTile is tile for a tint that follows the state, as an overdue bill turns
// from red to its category color once paid.
func tintTile(glyph string, ink func() style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))
	box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink().Alpha(0.12) }, ui.Snappy).Get), style.TextColor(ink))
	return box.Children(func() { ui.Icon(icon.Must(glyph)).Style(style.Width(18), style.Height(18)) })
}

// symbolTile shows a symbol's first letters in its palette tint.
func symbolTile(symbol string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := palette(t, len(symbol)+int(symbol[0]))
	r := []rune(symbol)
	return ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.14))).
		Children(func() {
			ui.Text(string(r[:min(2, len(r))])).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextColor(ink), style.NoShrink(true))
		})
}

// changeInk is green for gains, red for losses, else muted.
func changeInk(t *ui.Theme, change float64) style.Color {
	switch {
	case change > 0:
		return t.Success
	case change < 0:
		return t.Danger
	}
	return t.TextMuted
}

// changePill is a signed percent with a trend arrow.
func changePill(change float64) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := changeInk(t, change)
	glyph := "minus"
	switch {
	case change > 0:
		glyph = "trending-up"
	case change < 0:
		glyph = "trending-down"
	}
	pill := ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999))
	pill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get))
	return pill.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(12), style.Height(12)).ContentTransition(ui.ContentTransition{})
		kit.Numeric(fmt.Sprintf("%+.2f%%", change)).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

// palette is the i-th category color from the theme.
func palette(t *ui.Theme, i int) style.Color {
	inks := [...]style.Color{t.Accent, t.Success, t.Warning, t.Danger, t.Accent.Mix(t.Success, 0.5), t.Warning.Mix(t.Danger, 0.5)}
	return inks[(i%len(inks)+len(inks))%len(inks)]
}

// inversePair is the inverse fill and text, each defaulted alone.
func inversePair(t *ui.Theme) (style.Color, style.Color) {
	fill, text := t.Inverse, t.InverseText
	if fill == style.Transparent {
		fill = t.Text
	}
	if text == style.Transparent {
		text = t.Background
	}
	return fill, text
}

// fact is a small labeled value tile.
func fact(label, value string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(0.5)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).
		Children(func() {
			kit.Muted(label).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
			kit.Numeric(value).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.Width(style.Fill), style.SingleLine(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
}

// split is a stacked bar over a money legend.
func split(values []float64, names []string, currency string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	total := 0.0
	for _, v := range values {
		total += v
	}
	if total <= 0 || !finite(total) {
		panic("finance: split needs a positive finite total")
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
		// 条子从左长出来是一次性入场：相位由绘制自算（kit.Ramp），长满就不再索要帧。
		grow := kit.Ramp(600*time.Millisecond, ui.EaseOut)
		bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			k := grow(p)
			x := r.X
			for i, v := range values {
				w := r.W * float32(v/total) * k
				if w > 0 {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
				}
				x += w
			}
		}))
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			for i, v := range values {
				ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Width(t.Space(2)), style.Height(t.Space(2))).Style(style.NoShrink(true), style.Radius(999), style.Background(palette(t, i)))
					kit.Muted(names[i]).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
					money(v, currency).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0), style.TextAlign(style.End), style.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				}).Key(i)
			}
		})
	})
}
