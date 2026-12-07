package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BalanceOptions word the card; Change sits under the amount.
type BalanceOptions struct{ Label, Show, Hide, Mask, Change string }

// Balance shows rolling digits with a hide toggle; cue Toggle.
func Balance(amount float64, currency string, hidden *bool, o BalanceOptions) ui.Element {
	c := ui.Current()
	if hidden == nil || !finite(amount) || currency == "" {
		panic(fmt.Sprintf("finance: Balance needs a finite amount, a currency and bound state, got %v", amount))
	}
	def(&o.Label, "Available balance")
	def(&o.Show, "Show balance")
	def(&o.Hide, "Hide balance")
	def(&o.Mask, "••••••")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	var b ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile("wallet", s.Palette.Accent)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			name, glyph := o.Hide, "eye-off"
			if *hidden {
				name, glyph = o.Show, "eye"
			}
			b = kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Size(t.Space(9), t.Space(9)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.TextMuted)))
			b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy))
			b.Children(func() {
				ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).ContentTransition(ui.ContentTransition{})
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *hidden {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("mask")
			// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Mask).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2))), s.Transform{Scale: 0.9}, 0)
		} else {
			c.Key("amount")
			// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			value := money(amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2))).ContentTransition(ui.ContentTransition{Numeric: true})
			if amount < 0 {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				value.TextColor(s.Palette.Danger)
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(value, s.Transform{Scale: 0.9}, 0)
		}
		if o.Change != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Change).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
		}
	})
	if b.Clicked() {
		*hidden = !*hidden
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Balance", "visibility", "hidden", *hidden)
	}
	return root
}
