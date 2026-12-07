package finance

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransferOptions word the card; SentTo takes amount and account.
type TransferOptions struct{ Title, From, To, Amount, Confirm, Invalid, Done, SentTo string }

// Transfer moves an amount between accounts on confirm; cue Send.
func Transfer(from, to string, amount *string, currency string, confirmed *bool, o TransferOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if from == "" || to == "" || amount == nil || currency == "" || confirmed == nil {
		panic("finance: Transfer has invalid data")
	}
	def(&o.Title, "Transfer")
	def(&o.From, "From")
	def(&o.To, "To")
	def(&o.Amount, "Amount")
	def(&o.Confirm, "Confirm")
	def(&o.Invalid, "Enter a positive amount")
	def(&o.Done, "Sent")
	def(&o.SentTo, "%s sent to %s")
	t := c.Theme()
	account := func(label, name string, ink s.Color) {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).
			Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(label).Style(s.FontSize(t.Rem(0.7)))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					tile("landmark", ink).Size(t.Space(8), t.Space(8))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			})
	}
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	value, err := 0.0, error(nil)
	root.Children(func() {
		kit.CardHead("arrow-left-right", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				account(o.From, from, s.Palette.Accent)
				ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
					ui.Icon(icon.Must("arrow-right")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx)
				})
				account(o.To, to, s.Palette.Success)
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				kit.Muted(currency).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextInput(amount).Label(o.Amount).Style(s.FontSize(t.Rem(1.2)), s.Grow(1)).Disabled(*confirmed)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if in.Changed() {
					root.SetChanged()
					kit.Log("Transfer", "edited", "runes", utf8.RuneCountInString(*amount))
				}
			})
			value, err = strconv.ParseFloat(strings.TrimSpace(*amount), 64)
			valid := err == nil && value > 0 && finite(value)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !valid && strings.TrimSpace(*amount) != "" {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.Danger)).Children(func() {
					ui.Icon(icon.Must("circle-alert")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *confirmed && valid {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("sent")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.1)), s.TextColor(s.Palette.
					Success))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
					ui.Icon(icon.Must("circle-check")).Size(theme.IconSizePx, theme.IconSizePx)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.SentTo, moneyText(value, currency), to).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
				})
			}
			text, glyph := o.Confirm, "send"
			if *confirmed {
				text, glyph = o.Done, "check"
			}
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			confirm = kit.Press(ui.ButtonBase().Label(o.Confirm).Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText))).Disabled(!valid || *confirmed)
			confirm.Background(confirm.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(confirm.Hovered())).
				Mix(t.Success, unit(*confirmed)), ui.Snappy))
			confirm.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).ContentTransition(ui.ContentTransition{})
					ui.Text(text).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	if confirm.Clicked() && !*confirmed {
		if err != nil || value <= 0 || !finite(value) {
			panic("finance: Transfer confirmed an invalid amount")
		}
		*confirmed = true
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("Transfer", "confirmed")
	}
	return root, confirm
}
