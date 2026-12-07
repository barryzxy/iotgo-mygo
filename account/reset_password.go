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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("shield-check", o.Title, o.Subtitle)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			password := field(o.Password, "lock", &value.Password, true)
			score := passwordStrength(value.Password)
			long := utf8.RuneCountInString(value.Password) >= 8
			label, ink := o.Weak, style.Palette.Danger
			if score >= 2 {
				ink = style.Palette.Warning
			}
			if long && score >= 3 {
				label, ink = o.Strong, style.Palette.Success
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Grow(1), style.Gap(t.Space(1))).Children(func() {
					for i := range 4 {
						// TODO(mygo 1.0): .Height(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						seg := ui.Box().Style(style.Grow(1), style.Height(t.Space(1.25)), style.Radius(999))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						seg.Background(seg.AnimateColor("ink", t.SurfaceHover.Mix(ink, unit(i < score)), ui.Snappy))
					}
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				text := ui.Text(label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				text.TextColor(text.AnimateColor("ink", ink, ui.Snappy))
			})
			confirm := field(o.Confirm, "lock-keyhole", &value.Confirm, true)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if password.Changed() || confirm.Changed() {
				root.SetChanged()
			}
			if value.Confirm != "" && value.Confirm != value.Password {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("mismatch")
				note("circle-alert", o.Mismatch, style.Palette.Danger)
			}
		})
		score := passwordStrength(value.Password)
		valid := utf8.RuneCountInString(value.Password) >= 8 && score >= 2 && value.Password == value.Confirm
		submit = primary(o.Submit, "").Style(style.Width(style.Fill)).Disabled(!valid)
		if submit.Clicked() && valid {
			submit.SetChanged()
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("ResetPassword", "reset", "strength", score)
		}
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
