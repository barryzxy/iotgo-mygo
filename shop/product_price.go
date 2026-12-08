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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Role(ui.RoleGroup).Label(moneyText(current, currency))
	root.Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			money(current, currency).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
			if old > current {
				money(old, currency).Style(s.FontSize(t.Rem(0.9)), s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
				if off := percentOff(current, old); off > 0 {
					badge := ui.Row().Style(s.NoShrink(true), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Danger.Alpha(0.12)))
					kit.Arrive(badge, s.Transform{Scale: 0.8}, 120*time.Millisecond).Children(func() {
						ui.Textf(o.Save, off).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.NoShrink(true))
					})
				}
			}
		})
		if old > current {
			ui.Textf(o.Saving, moneyText(old-current, currency)).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Success))
		}
	})
	return root
}
