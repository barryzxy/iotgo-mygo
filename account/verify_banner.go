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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius*1.5), s.Background(s.Palette.
		Warning.Alpha(0.1)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Warning.Alpha(0.35))).Role(ui.RoleStatus)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	// 重发次数由信号持有，指针经 Watch 回写；“已发送”再从它派生，不另开同步。
	count := ptrInt(resent)
	sent := ui.NewMemoFunc(func() bool { return count.Get() > 0 }, func(a, b bool) bool { return a == b })
	root.Children(func() {
		icon := glyph("mail-warning", 20).Style(s.TextColor(s.Palette.Warning))
		kit.Arrive(icon, s.Transform{Rotate: -15, Scale: 1.2}, 200*time.Millisecond)
		ui.Textf(o.Message, email).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(t.Space(40)))
		b := kit.Press(ui.ButtonBase().Label(func() string {
			if sent.Get() && count.Get() < math.MaxInt {
				return o.Sent
			}
			return o.Resend
		}).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.NoShrink(true)).
			Disabled(func() bool { return count.Get() == math.MaxInt }))
		bHot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.Warning.Alpha(0.12).Mix(s.Palette.Warning.Alpha(0.22), unit(bHot.Get()))
		}, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Success, unit(sent.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Show(sent.Get, func() {
					kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.5}, 0)
					ui.Text(o.Sent).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				}, func() {
					kit.Arrive(glyph("send", 14), s.Transform{Scale: 0.5}, 0)
					ui.Text(o.Resend).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
		b.OnClick(func() {
			if count.Get() < math.MaxInt {
				count.Set(count.Get() + 1)
				root.SetChanged()
				sound.Play(sound.Send)
				kit.Log("VerifyBanner", "resent", "count", *resent)
			}
		})
	})
	return root
}
