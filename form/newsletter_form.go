package form

import (
	"time"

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
	t := ui.Untrack(c.Theme)
	root = ui.Box().Style(s.Width(s.Fill))
	// The row that is there leaves as the other arrives: both carry the same
	// exit, and Show swaps them when done flips.
	done := ui.NewSignal(false)
	sig := ptrString(email)
	swap := []s.Attr{
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
			Position:  true, Size: true, Opacity: true,
		}),
		s.Exit(s.Opacity(0), s.Y(-t.Space(2))),
	}
	root.Children(func() {
		ui.Show(done.Get, func() {
			row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Style(swap...)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.Done).Style(s.FontWeight(500))
			})
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Style(swap...).Children(func() {
				ui.TextInput(sig).Placeholder(o.Placeholder).Label(o.Label).Style(s.Grow(1))
				subscribe = primary(o.Subscribe).Disabled(func() bool { return !emailPattern.MatchString(sig.Get()) })
			})
		})
	})
	kit.Click(subscribe, sound.Success, func() {
		done.Set(true)
		kit.Log("NewsletterForm", "subscribed")
	})
	return root, subscribe
}
