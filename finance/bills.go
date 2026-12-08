package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bill is one due bill; Icon is a Lucide name.
type Bill struct {
	Name, Due string
	Amount    float64
	Icon      string
	Overdue   bool
}

// BillsOptions word the card; PayFor names each pay button.
type BillsOptions struct{ Title, Pay, PayFor, Paid, AllPaid string }

// Bills lists due bills under their unpaid total; cue Success.
func Bills(bills []Bill, paid *[]bool, currency string, o BillsOptions) ui.Element {
	c := ui.Current()
	if len(bills) == 0 || paid == nil || len(*paid) != len(bills) || currency == "" {
		panic("finance: Bills needs bills, one paid flag each and a currency")
	}
	due := 0.0
	for i, b := range bills {
		if b.Name == "" || b.Due == "" || b.Amount <= 0 || !finite(b.Amount) ||
			slices.IndexFunc(bills, func(x Bill) bool { return x.Name == b.Name }) != i {
			panic(fmt.Sprintf("finance: Bills bill %q needs a unique name, a due date and a positive amount", b.Name))
		}
		if !(*paid)[i] {
			due += b.Amount
		}
	}
	if !finite(due) {
		panic("finance: Bills total overflows")
	}
	def(&o.Title, "Upcoming bills")
	def(&o.Pay, "Pay")
	def(&o.PayFor, "Pay %s")
	def(&o.Paid, "Paid")
	def(&o.AllPaid, "All bills paid")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("calendar", o.Title, func() {
			money(due, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		if due == 0 {
			banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Margin(t.Space(2), t.Space(3), 0, t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Success.Alpha(0.1)), s.TextColor(s.Palette.
				Success)).Key("all")
			kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.AllPaid).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			})
		}
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3))).Key("rows")
		list.Children(func() {
			for i, b := range bills {
				c.Key(b.Name)
				done := (*paid)[i]
				late := b.Overdue && !done
				glyph := b.Icon
				if glyph == "" {
					glyph = "receipt"
				}
				ink := palette(t, i)
				if late {
					ink = s.Palette.Danger
				}
				var pay ui.Element
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(bills)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					tile(glyph, ink)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(b.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						when := kit.Muted(b.Due).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						if late {
							when.Style(s.TextColor(s.Palette.Danger))
						}
					})
					amount := money(b.Amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					if done {
						amount.Style(s.TextColor(s.Palette.TextMuted)).Strikethrough()
						kit.Arrive(kit.Chip(o.Paid, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
						return
					}
					name := fmt.Sprintf(o.PayFor, b.Name)
					pay = kit.Press(ui.ButtonBase().Label(name).Style(s.Radius(999), s.NoShrink(true), s.TextColor(s.Palette.AccentText)))
					pay.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(pay.Hovered())) }, ui.Snappy).Get))
					pay.Children(func() {
						ui.Text(o.Pay).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(3)), s.NoShrink(true))
					})
				})
				pay.OnClick(func() {
					if !done {
						(*paid)[i] = true
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("Bills", "paid", "index", i)
					}
				})
			}
		})
	})
	return root
}
