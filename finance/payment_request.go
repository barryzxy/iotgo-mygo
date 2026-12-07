package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaymentRequestOptions word the request; Requests takes the payer.
type PaymentRequestOptions struct{ Pay, Paid, Requests, Note string }

// PaymentRequest shows who asks for how much; cue Success.
func PaymentRequest(amount float64, payer, currency string, paid *bool, o PaymentRequestOptions) (root, pay ui.Element) {
	c := ui.Current()
	if amount <= 0 || !finite(amount) || payer == "" || currency == "" || paid == nil {
		panic(fmt.Sprintf("finance: PaymentRequest from %q needs a positive amount, a currency and bound state", payer))
	}
	def(&o.Pay, "Pay")
	def(&o.Paid, "Paid")
	def(&o.Requests, "%s requests")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			display.Avatar(payer, nil).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf(o.Requests, payer).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
				if o.Note != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
				}
			})
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		money(amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2)))
		name, glyph := o.Pay, "send-horizontal"
		if *paid {
			name, glyph = o.Paid, "circle-check"
		}
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		pay = kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
			AccentText)).Disabled(*paid))
		pay.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(pay.Hovered())).Mix(t.Success, unit(*paid)) }, ui.Snappy).Get))
		pay.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
				ui.Text(name).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	pay.OnClick(func() {
		if !*paid {
			*paid = true
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("PaymentRequest", "paid")
		}
	})
	return root, pay
}
