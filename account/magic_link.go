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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center))
	resentN := ptrInt(resent)
	root.Children(func() {
		env := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(16))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent)).Key(resentN.Peek())
		kit.Arrive(env, s.Transform{Y: -t.Space(3), Scale: 0.7, Rotate: -8}, 0).Children(func() {
			kit.Arrive(glyph("mail-check", 32), s.Transform{Scale: 0.5}, 150*time.Millisecond)
		})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true))
		ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			kit.Muted(o.Message).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center))
			ui.Text(email).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.TextAlign(s.Center))
		})
		b := outline(o.Resend, o.Resend, "rotate-cw", s.Palette.Text).Disabled(func() bool { return resentN.Get() == math.MaxInt })
		b.OnClick(func() {
			if resentN.Get() < math.MaxInt {
				resentN.Set(resentN.Get() + 1)
				root.SetChanged()
				sound.Play(sound.Send)
				kit.Log("MagicLink", "resent", "count", resentN.Peek())
			}
		})
		ui.Show(func() bool { return resentN.Get() > 0 }, func() {
			// “×N”跟着次数走：绑定成函数，第二次重发也能换字。
			kit.Muted(func() string { return fmt.Sprintf(o.Again, resentN.Get()) }).Style(s.FontSize(t.Rem(0.75)))
		})
	})
	return root
}
