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
	t := ui.Untrack(c.Theme)
	root = kit.Arrive(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetSection.Pad())), s.Transform{Y: t.Space(3)}, 0)
	// 视图只跑一次：错误随装配带进来就当场报一声，之后的文案由宿主换。
	if o.Error != "" {
		sound.Play(sound.Error)
		kit.Log("LoginBox", "error")
	}
	// 两个输入框写的是信号，提交钮读同一个信号：打字打到够格，它就亮。
	email, pass := ptrString(&value.Email), ptrString(&value.Password)
	root.Children(func() {
		FieldGroup(o.Email, FieldGroupOptions{}, func() {
			ui.TextInput(email).Style(s.Width(s.Fill))
		})
		FieldGroup(o.Password, FieldGroupOptions{}, func() {
			ui.TextInput(pass).Password(true).Style(s.Width(s.Fill))
		})
		choice.Check(o.Remember, &value.Remember)
		feedback.FieldError(o.Error)
		submit = primary(o.Submit).Style(s.Width(s.Fill)).Disabled(func() bool {
			return !(emailPattern.MatchString(email.Get()) && pass.Get() != "")
		})
	})
	kit.Click(submit, sound.Tap, func() {
		kit.Log("LoginBox", "submit", "remember", value.Remember)
	})
	return root, submit
}
