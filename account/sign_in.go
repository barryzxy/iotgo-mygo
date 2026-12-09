package account

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Credentials is one sign-in form.
type Credentials struct {
	Email, Password string
}

// SignInOptions word the form; Error shows a failed attempt.
// ErrorLive, when set, is read each frame for the error banner and cue.
type SignInOptions struct {
	Title, Subtitle, Email, Password, Forgot, Submit, Or, Continue string
	Error                                                          string
	ErrorLive                                                      *string
	ErrorSignal                                                    *ui.Signal[string]
}

// SignIn signs in with providers and forgot; cue Tap, Error.
func SignIn(value *Credentials, providers []string, action *string, o SignInOptions) (root, submit ui.Element) {
	c := ui.Current()
	if value == nil || action == nil {
		panic("account: SignIn needs value and action")
	}
	if len(providers) > 0 {
		unique("SignIn", providers)
	}
	def(&o.Title, "Welcome back")
	def(&o.Subtitle, "Sign in to your account")
	def(&o.Email, "Email")
	def(&o.Password, "Password")
	def(&o.Forgot, "Forgot password")
	def(&o.Submit, "Sign in")
	def(&o.Or, "or")
	def(&o.Continue, "Continue with %s")
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5)))
	// 错误、选择、输入都先落成信号：1.0 里视图只装配一次，
	// 闭合读宿主指针的话，谁也不会因为指针变了再看一眼。
	errText := func() string {
		if o.ErrorSignal != nil {
			return o.ErrorSignal.Get()
		}
		if o.ErrorLive != nil {
			return *o.ErrorLive
		}
		return o.Error
	}
	// 这一份是起手的错误文字，取它走 Untrack：errText 读的是宿主的信号，装配体里直接
	// Get 会被记成「读一次就再也不跟」，而真正跟着走的是下面那条 Watch / onFrame。
	errSig := ui.NewSignal(ui.Untrack(errText))
	errCue := func(e, was string) {
		if e != "" && e != was {
			sound.Play(sound.Error)
			kit.Log("SignIn", "error")
		}
	}
	if o.ErrorSignal != nil {
		ui.Watch(o.ErrorSignal.Get, func(e, was string) {
			errSig.Set(e)
			errCue(e, was)
		})
	} else {
		onFrame(errText, func(e, was string) {
			errSig.Set(e)
			errCue(e, was)
		})
	}
	act := ptrString(action)
	root.Children(func() {
		head("log-in", o.Title, o.Subtitle)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			email := ptrString(&value.Email)
			password := ptrString(&value.Password)
			emailEl := fieldSignal(o.Email, "mail", email, false)
			passEl := fieldSignal(o.Password, "lock", password, true)
			valid := func() bool { return validEmail(email.Get()) && password.Get() != "" }
			clear := func() { act.Set("") }
			emailEl.OnChange(clear)
			passEl.OnChange(clear)
			forgot := kit.Press(ui.ButtonBase().Label(o.Forgot).Style(s.AlignSelf(s.End), s.Padding(t.Space(0.5), t.Space(1)), s.Radius(t.Radius)))
			forgotHot := wireHover(forgot)
			forgot.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(forgotHot.Get())) }, ui.Snappy).Get))
			forgot.Children(func() {
				ui.Text(o.Forgot).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			forgot.OnClick(func() {
				act.Set("forgot")
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("SignIn", "forgot")
			})
			ui.DynamicOn(errSig.Get, func(msg string) {
				if msg != "" {
					note("circle-alert", msg, s.Palette.Danger).Key(msg)
				}
			})
			submit = primary(o.Submit, "").Style(s.Width(s.Fill)).Disabled(func() bool { return !valid() })
			submit.OnClick(func() {
				if valid() {
					act.Set("signin")
					submit.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("SignIn", "submit")
				}
			})
			if len(providers) == 0 {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
				kit.Muted(o.Or).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
			})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			list.Children(func() {
				for i, provider := range providers {
					b := providerButton(provider, o.Continue, func() bool { return act.Get() == provider }).Key(provider)
					kit.Stagger(list, b, i)
					b.OnClick(func() {
						act.Set(provider)
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("SignIn", "provider", "index", i)
					})
				}
			})
		})
	})
	return root, submit
}
