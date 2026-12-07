package account

import (
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasswordChange is one password change form.
type PasswordChange struct {
	Current, New string
}

// ChangePasswordOptions word the form and its two rules.
type ChangePasswordOptions struct{ Title, Current, New, Submit, Long, Different, Changed string }

// ChangePassword changes the current password; cue Success.
func ChangePassword(value *PasswordChange, o ChangePasswordOptions) (root, submit ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("account: ChangePassword needs a value")
	}
	def(&o.Title, "Change password")
	def(&o.Current, "Current password")
	def(&o.New, "New password")
	def(&o.Submit, "Update password")
	def(&o.Long, "At least 8 characters")
	def(&o.Different, "Different from the current one")
	def(&o.Changed, "Password updated")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	done := ui.Local(root, "done", func() bool { return false })
	root.Children(func() {
		head("lock-keyhole", o.Title, "")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			current := field(o.Current, "lock", &value.Current, true)
			newPassword := field(o.New, "lock-keyhole", &value.New, true)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if current.Changed() || newPassword.Changed() {
				*done = false
				root.SetChanged()
			}
		})
		long := utf8.RuneCountInString(value.New) >= 8
		different := value.New != "" && value.New != value.Current
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, rule := range []struct {
				text string
				ok   bool
			}{{o.Long, long}, {o.Different, different}} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.TextColor(row.AnimateColor("ink", t.TextMuted.Mix(t.Success, unit(rule.ok)), ui.Snappy)).Children(func() {
					c.Key(rule.ok)
					mark := "circle"
					if rule.ok {
						mark = "circle-check"
					}
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.5}, 0)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(rule.text).Style(s.FontSize(t.Rem(0.78)))
				})
			}
		})
		valid := value.Current != "" && long && different
		submit = primary(o.Submit, "").Style(s.Width(s.Fill)).Disabled(!valid)
		if *done {
			c.Key("done")
			note("circle-check", o.Changed, s.Palette.Success)
		}
		if submit.Clicked() && valid {
			*done = true
			submit.SetChanged()
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("ChangePassword", "changed")
		}
	})
	return root, submit
}
