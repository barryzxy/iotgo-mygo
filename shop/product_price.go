package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductPriceOptions word savings: Save the percent, Saving the amount.
type ProductPriceOptions struct{ Save, Saving string }

// ProductPrice shows a price, the struck old price, the saving.
func ProductPrice(current, old float64, currency string, o ProductPriceOptions) ui.Element {
	c := ui.Current()
	if current < 0 || old != 0 && old < current || !finite(current) || !finite(old) {
		panic(fmt.Sprintf("shop: ProductPrice needs old 0 or at least current, got %v and %v", current, old))
	}
	def(&o.Save, "%d%% off")
	def(&o.Saving, "You save %s")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Role(ui.RoleGroup).Label(moneyText(current, currency))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(current, currency).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
			if old > current {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(old, currency).Style(s.FontSize(t.Rem(0.9)), s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if off := percentOff(current, old); off > 0 {
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					badge := ui.Row().Style(s.NoShrink(true), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Danger.Alpha(0.12)))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(badge, s.Transform{Scale: 0.8}, 120*time.Millisecond).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf(o.Save, off).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.NoShrink(true))
					})
				}
			}
		})
		if old > current {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf(o.Saving, moneyText(old-current, currency)).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Success))
		}
	})
	return root
}
