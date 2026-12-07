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
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	w := bar.AnimateTo("progress", float32(value), ui.Smooth)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	tint := bar.AnimateColor("ink", color, ui.Snappy)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, tint, 999)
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
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(16)))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	draw := box.Keyframes("crychic.draw", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	ys := make([]float32, len(points))
	for i, point := range points {
		y := float32(0.5)
		if span > 0 {
			y = float32((point.Value - lo) / span)
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		ys[i] = box.AnimateTo(fmt.Sprint("y", i), y, ui.Smooth)
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	tint := box.AnimateColor("ink", ink, ui.Snappy)
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		pad := t.Space(1)
		at := func(i int) (float32, float32) {
			return r.X + pad + (r.W-2*pad)*float32(i)/float32(len(ys)-1), r.Y + pad + (r.H-2*pad)*(1-ys[i])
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
		p.FillPath(&area, tint.Alpha(0.12*draw))
		p.StrokePath(line.Trim(0, draw), t.Space(0.5), tint)
		if draw >= 1 {
			d := t.Space(2)
			p.Fill(ui.Rect{X: xn - d/2, Y: yn - d/2, W: d, H: d}, tint, 999)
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(theme.InsetChip.Pad()), style.Radius(999))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	pill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get))
	return pill.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(12), style.Height(12)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), v, i18n.NumberOptions{Integer: true})
}

// moneyText writes an amount as typography.Money shows it.
func moneyText(v float64, currency string) string {
	c := ui.Current()
	return currency + " " + i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), v, i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
}

// tile is a rounded square holding a tinted icon.
func tile(glyph string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}
