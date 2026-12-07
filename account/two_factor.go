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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(5))).Role(ui.RoleGroup)
	verifiedNow := ui.NewSignal(*verified)
	ui.Watch(func() bool { return *verified }, func(on, _ bool) {
		if on != verifiedNow.Get() {
			verifiedNow.Set(on)
			root.SetChanged()
		}
	})
	root.Children(func() {
		head("smartphone", o.Title, o.Subtitle)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			in := field(o.Code, "key-round", code, false)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			in.OnChange(func() {
				root.SetChanged()
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				for i := range 6 {
					// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					pip := ui.Box().Style(style.Grow(1), style.Height(t.Space(1)), style.Radius(999))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					pip.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						c := *code
						filled := i < len(c) && c[i] >= '0' && c[i] <= '9'
						return t.SurfaceHover.Mix(t.Accent, unit(filled))
					}, ui.Snappy).Get))
				}
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			resend := outline(o.Resend, o.Resend, "rotate-cw", style.Palette.Text).Disabled(*resent == math.MaxInt)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			resend.OnClick(func() {
				if *resent < math.MaxInt {
					*resent++
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("TwoFactor", "resent", "count", *resent)
				}
			})
			valid := sixDigits(*code)
			verify = primary(o.Verify, "shield-check").Style(style.Grow(1)).Disabled(func() bool { return !sixDigits(*code) || *verified })
			verify.OnClick(func() {
				if valid && !*verified {
					*verified = true
					verifiedNow.Set(true)
					verify.SetChanged()
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("TwoFactor", "verified")
				}
			})
		})
		ui.Show(verifiedNow.Get, func() {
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
