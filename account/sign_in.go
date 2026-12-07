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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5)))
	errText := func() string {
		if o.ErrorSignal != nil {
			return o.ErrorSignal.Get()
		}
		if o.ErrorLive != nil {
			return *o.ErrorLive
		}
		return o.Error
	}
	if o.ErrorSignal != nil {
		ui.Watch(o.ErrorSignal.Get, func(e, was string) {
			if e != "" && e != was {
				sound.Play(sound.Error)
				kit.Log("SignIn", "error")
			}
			if e != was {
				root.SetChanged()
			}
		})
	} else {
		onFrame(errText, func(e, was string) {
			if e != "" && e != was {
				sound.Play(sound.Error)
				kit.Log("SignIn", "error")
			}
			root.SetChanged()
		})
	}
	valid := false
	root.Children(func() {
		head("log-in", o.Title, o.Subtitle)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			email := field(o.Email, "mail", &value.Email, false)
			password := field(o.Password, "lock", &value.Password, true)
			clear := func() {
				*action = ""
				root.SetChanged()
			}
			email.OnChange(clear)
			password.OnChange(clear)
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			forgot := kit.Press(ui.ButtonBase().Label(o.Forgot).Style(s.AlignSelf(s.End), s.Padding(t.Space(0.5), t.Space(1)), s.Radius(t.Radius)))
			forgotHot := wireHover(forgot)
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			forgot.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(forgotHot.Get())) }, ui.Snappy).Get))
			forgot.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Forgot).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			forgot.OnClick(func() {
				*action = "forgot"
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("SignIn", "forgot")
			})
			ui.Show(func() bool { return errText() != "" }, func() {
				note("circle-alert", errText(), s.Palette.Danger).Key(errText())
			})
		})
		valid = validEmail(value.Email) && value.Password != ""
		submit = primary(o.Submit, "").Style(s.Width(s.Fill)).Disabled(!valid)
		if len(providers) == 0 {
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Or).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		list.Children(func() {
			for i, provider := range providers {
				b := providerButton(provider, o.Continue, *action == provider).Key(provider)
				kit.Stagger(list, b, i)
				// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*action = provider
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("SignIn", "provider", "index", i)
				})
			}
		})
	})
	submit.OnClick(func() {
		if valid {
			*action = "signin"
			submit.SetChanged()
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("SignIn", "submit")
		}
	})
	return root, submit
}
