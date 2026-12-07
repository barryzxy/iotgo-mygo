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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	done := ui.Local(root, "done", func() bool { return false })
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	swap := ui.ElementTransition{Exit: &ui.Motion{Opacity: 0, Y: -t.Space(2)}}
	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *done {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			row := ui.Row().Key("done").Style(s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Transition(swap)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.Done).Style(s.FontWeight(500))
			})
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Key("form").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(swap).Children(func() {
			edited(root, ui.TextInput(email).Placeholder(o.Placeholder).Label(o.Label).Style(s.Grow(1)))
			subscribe = primary(o.Subscribe).Disabled(!emailPattern.MatchString(*email))
		})
	})
	kit.Click(subscribe, sound.Success, func() {
		*done = true
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
		kit.Log("NewsletterForm", "subscribed")
	})
	return root, subscribe
}
