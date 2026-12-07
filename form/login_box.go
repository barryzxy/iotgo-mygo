package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Login is the value a LoginBox edits.
type Login struct {
	Email, Password string
	Remember        bool
}

// LoginBoxOptions tune a LoginBox.
type LoginBoxOptions struct {
	// Email, Password, Remember and Submit are labels.
	Email, Password, Remember, Submit string
	// Error is the caller's sign-in failure; it shakes in.
	Error string
}

// LoginBox takes email, password and remember on a card.
func LoginBox(value *Login, o LoginBoxOptions) (root, submit ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("form: LoginBox needs a value")
	}
	def(&o.Email, "Email")
	def(&o.Password, "Password")
	def(&o.Remember, "Remember me")
	def(&o.Submit, "Sign in")
	t := c.Theme()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = kit.Arrive(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetSection.Pad())), s.Transform{Y: t.Space(3)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "error", func() string { return o.Error })
	if o.Error != *shown {
		if *shown = o.Error; o.Error != "" {
			sound.Play(sound.Error)
			kit.Log("LoginBox", "error")
		}
	}
	root.Children(func() {
		FieldGroup(o.Email, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Email in a *ui.Signal and pass it
			edited(root, ui.TextInput(&value.Email).Style(s.Width(s.Fill)))
		})
		FieldGroup(o.Password, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Password in a *ui.Signal and pass it
			edited(root, ui.TextInput(&value.Password).Password(true).Style(s.Width(s.Fill)))
		})
		edited(root, choice.Check(o.Remember, &value.Remember))
		feedback.FieldError(o.Error)
		ok := emailPattern.MatchString(value.Email) && value.Password != ""
		submit = primary(o.Submit).Style(s.Width(s.Fill)).Disabled(!ok)
	})
	kit.Click(submit, sound.Tap, func() {
		kit.Log("LoginBox", "submit", "remember", value.Remember)
	})
	return root, submit
}
