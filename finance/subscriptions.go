package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Subscription is one recurring charge; Plan and Icon are optional.
type Subscription struct {
	Name, Next string
	Amount     float64
	Plan, Icon string
}

// SubscriptionsOptions word the card; Renews takes the next date.
type SubscriptionsOptions struct{ Title, Renews string }

// Subscriptions lists recurring charges with their next renewal.
func Subscriptions(rows []Subscription, currency string, o SubscriptionsOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 || currency == "" {
		panic("finance: Subscriptions needs rows and a currency")
	}
	for _, row := range rows {
		if row.Name == "" || row.Next == "" || row.Amount < 0 || !finite(row.Amount) {
			panic(fmt.Sprintf("finance: Subscriptions row %q needs a next date and an amount of zero or more", row.Name))
		}
	}
	def(&o.Title, "Subscriptions")
	def(&o.Renews, "Renews %s")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("repeat", o.Title, func() { kit.Chip(fmt.Sprint(len(rows)), s.Palette.TextMuted) })
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, row := range rows {
				glyph := row.Icon
				if glyph == "" {
					glyph = "repeat"
				}
				line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(rows)-1))), s.BorderWidth(0, 0, 1, 0)).Key(i)
				kit.Stagger(list, line, i).Children(func() {
					tile(glyph, palette(t, i))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(row.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						meta := fmt.Sprintf(o.Renews, row.Next)
						if row.Plan != "" {
							meta = row.Plan + " · " + meta
						}
						kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
					})
					money(row.Amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
