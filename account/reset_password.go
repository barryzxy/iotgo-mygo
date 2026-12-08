package account

import (
	"unicode"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ResetValue is one password reset form.
type ResetValue struct {
	Password, Confirm string
}

// ResetPasswordOptions word the reset form.
type ResetPasswordOptions struct{ Title, Subtitle, Password, Confirm, Submit, Weak, Strong, Mismatch string }

// ResetPassword resets with strength and confirmation; cue Success.
func ResetPassword(value *ResetValue, o ResetPasswordOptions) (root, submit ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("account: ResetPassword needs a value")
	}
	def(&o.Title, "Choose a new password")
	def(&o.Subtitle, "Mix letters, numbers and symbols.")
	def(&o.Password, "New password")
	def(&o.Confirm, "Confirm password")
	def(&o.Submit, "Reset password")
	def(&o.Weak, "Weak")
	def(&o.Strong, "Strong")
	def(&o.Mismatch, "Passwords do not match")
	t := ui.Untrack(c.Theme)
	root = card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(5))).Role(ui.RoleGroup)
	// 强度、长度、是否一致都读字段各自的信号：宿主值只是普通字段，
	// 改了不会让任何绑定重跑。
	pass := ptrString(&value.Password)
	conf := ptrString(&value.Confirm)
	score := func() int { return passwordStrength(pass.Get()) }
	long := func() bool { return utf8.RuneCountInString(pass.Get()) >= 8 }
	valid := func() bool { return long() && score() >= 2 && pass.Get() == conf.Get() }
	mismatch := func() bool { return conf.Get() != "" && conf.Get() != pass.Get() }
	label := func() string {
		if long() && score() >= 3 {
			return o.Strong
		}
		return o.Weak
	}
	ink := func() style.Color {
		switch {
		case long() && score() >= 3:
			return style.Palette.Success
		case score() >= 2:
			return style.Palette.Warning
		}
		return style.Palette.Danger
	}
	root.Children(func() {
		head("shield-check", o.Title, o.Subtitle)
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			fieldSignal(o.Password, "lock", pass, true)
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				ui.Row().Style(style.Grow(1), style.Gap(t.Space(1))).Children(func() {
					for i := range 4 {
						seg := ui.Box().Style(style.Grow(1), style.Height(t.Space(1.25)), style.Radius(999))
						seg.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(ink(), unit(i < score())) }, ui.Snappy).Get))
					}
				})
				text := ui.Text(label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true))
				text.Style(style.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get))
			})
			fieldSignal(o.Confirm, "lock-keyhole", conf, true)
			ui.Show(mismatch, func() {
				note("circle-alert", o.Mismatch, style.Palette.Danger).Key("mismatch")
			})
		})
		submit = primary(o.Submit, "").Style(style.Width(style.Fill)).Disabled(func() bool { return !valid() })
		submit.OnClick(func() {
			if valid() {
				submit.SetChanged()
				sound.Play(sound.Success)
				kit.Log("ResetPassword", "reset", "strength", score())
			}
		})
	})
	return root, submit
}

func passwordStrength(s string) int {
	score := 0
	if utf8.RuneCountInString(s) >= 8 {
		score++
	}
	classes := [4]bool{}
	for _, r := range s {
		switch {
		case unicode.IsLower(r):
			classes[0] = true
		case unicode.IsUpper(r):
			classes[1] = true
		case unicode.IsDigit(r):
			classes[2] = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			classes[3] = true
		}
	}
	for _, present := range classes {
		if present {
			score++
		}
	}
	return min(4, score)
}
