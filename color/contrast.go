package color

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContrastOptions tune a Contrast.
type ContrastOptions struct {
	// Sample is shown text; AA and AAA name marks.
	Sample, AA, AAA string
	// Pass and Fail tell assistive technology each result.
	Pass, Fail string
}

// Contrast shows fg on bg, its ratio and marks.
func Contrast(fg, bg style.Color, o ContrastOptions) ui.Element {
	c := ui.Current()
	def(&o.Sample, "Aa")
	def(&o.AA, "AA")
	def(&o.AAA, "AAA")
	def(&o.Pass, "passes")
	def(&o.Fail, "fails")
	t := c.Theme()
	r := ratio(fg.Over(bg), bg)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(3)), style.Align(style.Center))
	return root.Children(func() {
		card := ui.Box().Style(style.Width(t.Space(20)), style.Height(t.Space(14))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		card.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, ui.Snappy).Get)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			s := ui.Text(o.Sample).Style(style.FontSize(t.Rem(1.75)), style.FontWeight(style.Bold))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			s.TextColor(ui.AnimateColorTo(func() style.Color { return fg }, ui.Snappy).Get)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Gap(t.Space(1.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf("%.2f:1", r)).Style(style.FontSize(t.Rem(1.25)), style.FontWeight(style.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(2))).Children(func() {
				mark(o.AA, r >= 4.5, o)
				mark(o.AAA, r >= 7, o)
			})
		})
	})
}

// mark is a pass or fail pill.
func mark(name string, pass bool, o ContrastOptions) {
	c := ui.Current()
	t := c.Theme()
	tint, glyph, word := style.Palette.Danger, "x", o.Fail
	if pass {
		tint, glyph, word = style.Palette.Success, "check", o.Pass
	}
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	m := ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999), style.TextColor(style.Palette.AccentText)).
		Role(ui.RoleText).Label(name + " " + word)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	m.Style(style.Background(ui.AnimateColorTo(func() style.Color { return tint }, ui.Snappy).Get)).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold))
	})
}
