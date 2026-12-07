package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FreeShippingOptions word the bar; Remaining takes the amount left.
type FreeShippingOptions struct{ Remaining, Free string }

// FreeShipping fills a bar toward free shipping, green when reached.
func FreeShipping(amount, threshold float64, currency string, o FreeShippingOptions) ui.Element {
	c := ui.Current()
	if amount < 0 || threshold <= 0 || !finite(amount) || !finite(threshold) || currency == "" {
		panic(fmt.Sprintf("shop: FreeShipping needs amounts and a positive threshold, got %v of %v", amount, threshold))
	}
	def(&o.Remaining, "%s away from free shipping")
	def(&o.Free, "Free shipping unlocked")
	t := c.Theme()
	done := amount >= threshold
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	ink := root.AnimateColor("ink", t.Accent.Mix(t.Success, unit(done)), ui.Snappy)
	root.Children(func() {
		// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		tile := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
		glyph := "truck"
		if done {
			glyph = "package-check"
		}
		tile.Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(18), s.Height(18)).ContentTransition(ui.ContentTransition{})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
			text := o.Free
			if !done {
				text = fmt.Sprintf(o.Remaining, moneyText(threshold-amount, currency))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			label := ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill)).ContentTransition(ui.ContentTransition{})
			if done {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
				label.Style(s.FontWeight(s.Bold)).Style(s.TextColor(ink))
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				bar := ui.Box().Style(s.Grow(1), s.Height(t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Surface))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				share := bar.AnimateTo("share", float32(min(1, amount/threshold)), ui.Smooth)
				bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					if share > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*share), H: r.H}, ink, 999)
					}
				}))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(moneyText(threshold, currency)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
		})
	})
	return root
}
