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

// MagicLinkOptions word the card; Again takes the resend count.
type MagicLinkOptions struct{ Title, Message, Resend, Again string }

// MagicLink shows check-email state with resend; cue Send.
func MagicLink(email string, resent *int, o MagicLinkOptions) ui.Element {
	c := ui.Current()
	if !validEmail(email) || resent == nil || *resent < 0 {
		panic(fmt.Sprintf("account: MagicLink %q needs an email and resend state", email))
	}
	def(&o.Title, "Check your email")
	def(&o.Message, "We sent a sign-in link to")
	def(&o.Resend, "Resend")
	def(&o.Again, "Sent again ×%d")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center))
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*resent)
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		env := ui.Box().Size(t.Space(16), t.Space(16)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(env, s.Transform{Y: -t.Space(3), Scale: 0.7, Rotate: -8}, 0).Children(func() {
			kit.Arrive(glyph("mail-check", 32), s.Transform{Scale: 0.5}, 150*time.Millisecond)
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Message).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(email).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.TextAlign(s.Center))
		})
		b := outline(o.Resend, o.Resend, "rotate-cw", s.Palette.Text).Disabled(*resent == math.MaxInt)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && *resent < math.MaxInt {
			*resent++
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("MagicLink", "resent", "count", *resent)
		}
		if *resent > 0 {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Again, *resent)).Style(s.FontSize(t.Rem(0.75)))
		}
	})
	return root
}
