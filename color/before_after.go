package color

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BeforeAfterOptions tune a BeforeAfter.
type BeforeAfterOptions struct {
	// Before and After caption the two swatches.
	Before, After string
}

// BeforeAfter sets two swatches apart with an arrow.
func BeforeAfter(before, after s.Color, o BeforeAfterOptions) ui.Element {
	c := ui.Current()
	def(&o.Before, "Before")
	def(&o.After, "After")
	t := c.Theme()
	side := func(caption string, col s.Color) {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			swatch(col, t.Space(16), t.Space(16))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(caption).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(hexOf(col)).Style(s.FontSize(t.Rem(0.75))).ContentTransition(ui.ContentTransition{})
		})
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		side(o.Before, before)
		arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(arrow, s.Transform{X: -t.Space(2)}, 150*time.Millisecond)
		side(o.After, after)
	})
}
