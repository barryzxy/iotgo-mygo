package account

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TwoFactorOptions word the verification card.
type TwoFactorOptions struct{ Title, Subtitle, Code, Resend, Verify, Verified string }

// TwoFactor verifies six digits with resend; cue Success.
func TwoFactor(code *string, resent *int, verified *bool, o TwoFactorOptions) (root, verify ui.Element) {
	c := ui.Current()
	if code == nil || resent == nil || *resent < 0 || verified == nil {
		panic("account: TwoFactor needs code and state")
	}
	def(&o.Title, "Two-step verification")
	def(&o.Subtitle, "Enter the code from your authenticator app.")
	def(&o.Code, "Six-digit code")
	def(&o.Resend, "Resend")
	def(&o.Verify, "Verify")
	def(&o.Verified, "Verified")
	t := ui.Untrack(c.Theme)
	root = card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(5))).Role(ui.RoleGroup)
	// 三位宿主状态先镜像成信号：进度点、可用性与已验证提示都绑在信号上。
	codeSig := ptrString(code)
	resentN := ptrInt(resent)
	verifiedSig := ptrBool(verified)
	valid := func() bool { return sixDigits(codeSig.Get()) && !verifiedSig.Get() }
	root.Children(func() {
		head("smartphone", o.Title, o.Subtitle)
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			fieldSignal(o.Code, "key-round", codeSig, false)
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				for i := range 6 {
					pip := ui.Box().Style(style.Grow(1), style.Height(t.Space(1)), style.Radius(999))
					pip.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						c := codeSig.Get()
						filled := i < len(c) && c[i] >= '0' && c[i] <= '9'
						return t.SurfaceHover.Mix(t.Accent, unit(filled))
					}, ui.Snappy).Get))
				}
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			resend := outline(o.Resend, o.Resend, "rotate-cw", style.Palette.Text).Disabled(func() bool { return resentN.Get() == math.MaxInt })
			resend.OnClick(func() {
				if resentN.Get() < math.MaxInt {
					resentN.Set(resentN.Get() + 1)
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("TwoFactor", "resent", "count", resentN.Peek())
				}
			})
			verify = primary(o.Verify, "shield-check").Style(style.Grow(1)).Disabled(func() bool { return !valid() })
			verify.OnClick(func() {
				if valid() {
					verifiedSig.Set(true)
					verify.SetChanged()
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("TwoFactor", "verified")
				}
			})
		})
		ui.Show(verifiedSig.Get, func() {
			note("circle-check", o.Verified, style.Palette.Success).Key("verified")
		})
	})
	return root, verify
}

func sixDigits(s string) bool {
	if len(s) != 6 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
