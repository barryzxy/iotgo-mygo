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
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("calendar", o.Title, func() {
			money(due, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		if due == 0 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("all")
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Margin(t.Space(2), t.Space(3), 0, t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Success.Alpha(0.1)), s.TextColor(s.Palette.
				Success))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Size(theme.IconSizePx, theme.IconSizePx)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.AllPaid).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			})
		}
		c.Key("rows")
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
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
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(bills)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(bills)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					tile(glyph, ink)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(b.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						when := kit.Muted(b.Due).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						if late {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							when.TextColor(s.Palette.Danger)
						}
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					amount := money(b.Amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					if done {
						// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						amount.TextColor(s.Palette.TextMuted).Strikethrough()
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(kit.Chip(o.Paid, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
						return
					}
					name := fmt.Sprintf(o.PayFor, b.Name)
					pay = kit.Press(ui.ButtonBase().Label(name).Style(s.Radius(999), s.NoShrink(true), s.TextColor(s.Palette.AccentText)))
					pay.Background(pay.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(pay.Hovered())), ui.Snappy))
					pay.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Pay).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(3)), s.NoShrink(true))
					})
				})
				if !done && pay.Clicked() {
					(*paid)[i] = true
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("Bills", "paid", "index", i)
				}
			}
		})
	})
	return root
}
