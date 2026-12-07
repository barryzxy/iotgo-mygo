package account

import (
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignUpValue is one registration form.
type SignUpValue struct {
	Name, Email, Password string
	Terms                 bool
}

// SignUpOptions word the form.
type SignUpOptions struct{ Title, Subtitle, Name, Email, Password, Rule, Terms, Submit string }

// SignUp registers with terms; cue Success.
func SignUp(value *SignUpValue, o SignUpOptions) (root, submit ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("account: SignUp needs a value")
	}
	def(&o.Title, "Create your account")
	def(&o.Subtitle, "Start your 14-day free trial")
	def(&o.Name, "Name")
	def(&o.Email, "Email")
	def(&o.Password, "Password")
	def(&o.Rule, "At least 8 characters")
	def(&o.Terms, "Accept terms")
	def(&o.Submit, "Create account")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("user-plus", o.Title, o.Subtitle)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			name := field(o.Name, "user", &value.Name, false)
			email := field(o.Email, "mail", &value.Email, false)
			password := field(o.Password, "lock", &value.Password, true)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if name.Changed() || email.Changed() || password.Changed() {
				root.SetChanged()
			}
			long := utf8.RuneCountInString(value.Password) >= 8
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rule := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			rule.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, unit(long)) }, ui.Snappy).Get)).Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(long)
				mark := "circle"
				if long {
					mark = "circle-check"
				}
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.5}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Rule).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		terms := kit.Press(ui.ButtonBase().Label(o.Terms).Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), 0), s.Radius(t.Radius)).Checked(value.Terms))
		terms.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				tick(value.Terms, terms.Hovered())
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Terms).Style(s.FontSize(t.Rem(0.82)), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes value.Terms, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		terms.OnClick(func() {
			value.Terms = !value.Terms
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("SignUp", "terms", value.Terms)
		})
		valid := strings.TrimSpace(value.Name) != "" && validEmail(value.Email) && utf8.RuneCountInString(value.Password) >= 8 && value.Terms
		submit = primary(o.Submit, "").Style(s.Width(s.Fill)).Disabled(!valid)
		submit.OnClick(func() {
			if valid {
				submit.SetChanged()
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("SignUp", "created")
			}
		})
	})
	return root, submit
}
