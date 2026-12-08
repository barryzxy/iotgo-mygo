package form

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NewsletterFormOptions tune a NewsletterForm.
type NewsletterFormOptions struct {
	// Label, Placeholder, Subscribe and Done are caller copy.
	Label, Placeholder, Subscribe, Done string
}

// NewsletterForm takes an email; on subscribe a thank-you swaps in.
func NewsletterForm(email *string, o NewsletterFormOptions) (root, subscribe ui.Element) {
	c := ui.Current()
	if email == nil {
		panic("form: NewsletterForm needs an email")
	}
	def(&o.Label, "Email")
	def(&o.Placeholder, "you@example.com")
	def(&o.Subscribe, "Subscribe")
	def(&o.Done, "You're subscribed.")
	t := c.Theme()
	root = ui.Box().Style(s.Width(s.Fill))
	done := ui.NewSignal[bool](false)
	swap := ui.ElementTransition{Exit: &ui.Motion{Opacity: 0, Y: -t.Space(2)}}
	root.Children(func() {
		if done.Peek() {
			row := ui.Row().Key("done").Style(s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Transition(swap)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.Done).Style(s.FontWeight(500))
			})
			return
		}
		ui.Row().Key("form").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(swap).Children(func() {
			edited(root, ui.TextInput(email).Placeholder(o.Placeholder).Label(o.Label).Style(s.Grow(1)))
			subscribe = primary(o.Subscribe).Disabled(!emailPattern.MatchString(*email))
		})
	})
	kit.Click(subscribe, sound.Success, func() {
		done.Set(true)
		c.AnimationFrame()
		kit.Log("NewsletterForm", "subscribed")
	})
	return root, subscribe
}
