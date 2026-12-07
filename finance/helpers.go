// Package finance holds money and market components.
package finance

import (
	"fmt"
	"math"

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
	return currency + " " + i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), value, o)
}

func money(value float64, currency string) ui.Element {
	if currency == "" || !finite(value) {
		panic(fmt.Sprintf("finance: invalid money %v", value))
	}
	return typography.Money(value, currency)
}

// tile is a rounded square holding a tinted icon.
func tile(glyph string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Size(t.Space(10), t.Space(10)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { ui.Icon(icon.Must(glyph)).Size(18, 18) })
}

// symbolTile shows a symbol's first letters in its palette tint.
func symbolTile(symbol string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	ink := palette(t, len(symbol)+int(symbol[0]))
	r := []rune(symbol)
	// TODO(mygo 1.0): .Background(ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Size(t.Space(10), t.Space(10)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.14))).
		Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
	ink := changeInk(t, change)
	glyph := "minus"
	switch {
	case change > 0:
		glyph = "trending-up"
	case change < 0:
		glyph = "trending-down"
	}
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	pill.Background(pill.AnimateColor("bg", ink.Alpha(0.12), ui.Snappy)).TextColor(pill.AnimateColor("ink", ink, ui.Snappy))
	return pill.Children(func() {
		ui.Icon(icon.Must(glyph)).Size(12, 12).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(0.5)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).
		Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(label).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(value).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.Width(style.Fill), style.SingleLine(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
}

// split is a stacked bar over a money legend.
func split(values []float64, names []string, currency string) {
	c := ui.Current()
	t := c.Theme()
	total := 0.0
	for _, v := range values {
		total += v
	}
	if total <= 0 || !finite(total) {
		panic("finance: split needs a positive finite total")
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
		shares := make([]float32, len(values))
		for i, v := range values {
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			shares[i] = bar.AnimateTo(fmt.Sprint("s", i), float32(v/total), ui.Smooth)
		}
		bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			x := r.X
			for i, s := range shares {
				w := r.W * s
				if w > 0 {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
				}
				x += w
			}
		}))
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			for i, v := range values {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .Background(palette(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(2), t.Space(2)).Style(style.NoShrink(true), style.Radius(999), style.Background(palette(t, i)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(names[i]).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(v, currency).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0), style.TextAlign(style.End), style.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
		})
	})
}
