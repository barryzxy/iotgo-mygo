package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is one saved payment card.
type Card struct {
	ID, Brand, Last4, Expiry string
}

// PaymentMethodsOptions word the card; Ending, Expires and Label are formats.
type PaymentMethodsOptions struct{ Title, Ending, Expires, Default, Label string }

// PaymentMethods picks the default card; cue Select.
func PaymentMethods(cards []Card, chosen *string, o PaymentMethodsOptions) ui.Element {
	c := ui.Current()
	if len(cards) == 0 || chosen == nil {
		panic("account: PaymentMethods needs cards and a choice")
	}
	ids := make([]string, len(cards))
	for i, card := range cards {
		if card.Brand == "" || len(card.Last4) != 4 || card.Expiry == "" {
			panic(fmt.Sprintf("account: PaymentMethods %q needs a brand, four last digits and expiry", card.ID))
		}
		ids[i] = card.ID
	}
	unique("PaymentMethods", ids)
	def(&o.Title, "Payment methods")
	def(&o.Ending, "•••• %s")
	def(&o.Expires, "Expires %s")
	def(&o.Default, "Default")
	def(&o.Label, "%s ending %s")
	t := c.Theme()
	inks := []s.Color{s.Palette.Accent, s.Palette.Warning, s.Palette.Success, s.Palette.Danger}
	root := card().Role(ui.RoleRadioGroup)
	root.Children(func() {
		kit.CardHead("credit-card", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, card := range cards {
				on := *chosen == card.ID
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, card.Brand, card.Last4)).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)).Checked(on)).Key(card.ID)
				bHot := wireHover(b)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.06), unit(on))
				}, ui.Snappy).Get))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						ink := inks[i%len(inks)]
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(ink.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						face := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Radius(t.Radius*0.75), s.Padding(t.Space(1)), s.Background(ink.Alpha(0.16)), s.TextColor(ink))
						face.Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(card.Brand).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						})
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Textf(o.Ending, card.Last4).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Expires, card.Expiry)).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						})
						if on {
							kit.Arrive(kit.Chip(o.Default, s.Palette.Accent), s.Transform{Scale: 0.6}, 0).Key("default")
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if *chosen != card.ID {
						*chosen = card.ID
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("PaymentMethods", "default", "index", i)
					}
				})
			}
		})
	})
	return root
}
