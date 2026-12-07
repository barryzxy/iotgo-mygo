package account

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifyBannerOptions word the banner; Message takes the email.
type VerifyBannerOptions struct{ Message, Resend, Sent string }

// VerifyBanner asks to verify an email with resend; cue Send.
func VerifyBanner(email string, resent *int, o VerifyBannerOptions) ui.Element {
	c := ui.Current()
	if !validEmail(email) || resent == nil || *resent < 0 {
		panic(fmt.Sprintf("account: VerifyBanner %q needs an email and resend count", email))
	}
	def(&o.Message, "Verify %s to keep your account secure.")
	def(&o.Resend, "Resend email")
	def(&o.Sent, "Email sent")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.Palette.Warning.Alpha(0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius*1.5), s.Background(s.Palette.
		Warning.Alpha(0.1)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Warning.Alpha(0.35))).Role(ui.RoleStatus)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		icon := glyph("mail-warning", 20).Style(s.TextColor(s.Palette.Warning))
		kit.Arrive(icon, s.Transform{Rotate: -15, Scale: 1.2}, 200*time.Millisecond)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf(o.Message, email).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(t.Space(40)))
		sent := *resent > 0
		text, mark := o.Resend, "send"
		if sent {
			text, mark = o.Sent, "check"
		}
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Resend).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.NoShrink(true)).
			Disabled(*resent == math.MaxInt))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", s.Palette.Warning.Alpha(0.12).Mix(s.Palette.Warning.Alpha(0.22), unit(b.Hovered())), ui.Snappy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.Success, unit(sent)), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(sent)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.5}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && *resent < math.MaxInt {
			*resent++
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("VerifyBanner", "resent", "count", *resent)
		}
	})
	return root
}
