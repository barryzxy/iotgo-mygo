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
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("user-plus", o.Title, o.Subtitle)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			// 字段、条款、规则都读信号：1.0 的绑定只跟信号，宿主那几个
			// 普通字段自己变了不通知任何人。
			name := ptrString(&value.Name)
			email := ptrString(&value.Email)
			password := ptrString(&value.Password)
			terms := ptrBool(&value.Terms)
			fieldSignal(o.Name, "user", name, false)
			fieldSignal(o.Email, "mail", email, false)
			fieldSignal(o.Password, "lock", password, true)
			long := func() bool { return utf8.RuneCountInString(password.Get()) >= 8 }
			valid := func() bool {
				return strings.TrimSpace(name.Get()) != "" && validEmail(email.Get()) && long() && terms.Get()
			}
			rule := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center))
			rule.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, unit(long())) }, ui.Snappy).Get)).Key("rule").Children(func() {
				ui.Show(long, func() {
					kit.Arrive(glyph("circle-check", 14), s.Transform{Scale: 0.5}, 0)
				}, func() {
					kit.Arrive(glyph("circle", 14), s.Transform{Scale: 0.5}, 0)
				})
				ui.Text(o.Rule).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			})
			accept := kit.Press(ui.ButtonBase().Label(o.Terms).Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), 0), s.Radius(t.Radius)).Checked(terms.Get))
			acceptHot := wireHover(accept)
			accept.Children(func() {
				ui.Row().Style(s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					tick(terms.Get, acceptHot)
					ui.Text(o.Terms).Style(s.FontSize(t.Rem(0.82)), s.NoShrink(true))
				})
			})
			accept.OnClick(func() {
				terms.Set(!terms.Get())
				sound.Play(sound.Toggle)
				kit.Log("SignUp", "terms", terms.Peek())
			})
			submit = primary(o.Submit, "").Style(s.Width(s.Fill)).Disabled(func() bool { return !valid() })
			submit.OnClick(func() {
				if valid() {
					submit.SetChanged()
					sound.Play(sound.Success)
					kit.Log("SignUp", "created")
				}
			})
		})
	})
	return root, submit
}
