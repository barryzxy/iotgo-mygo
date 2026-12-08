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
	root = kit.Arrive(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetSection.Pad())), s.Transform{Y: t.Space(3)}, 0)
	shown := ui.NewSignal[string](o.Error)
	if o.Error != shown.Peek() {
		if shown.Set(o.Error); o.Error != "" {
			sound.Play(sound.Error)
			kit.Log("LoginBox", "error")
		}
	}
	root.Children(func() {
		FieldGroup(o.Email, FieldGroupOptions{}, func() {
			edited(root, ui.TextInput(&value.Email).Style(s.Width(s.Fill)))
		})
		FieldGroup(o.Password, FieldGroupOptions{}, func() {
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
