package input

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifyFieldOptions tune a VerifyField.
type VerifyFieldOptions struct {
	// Placeholder, Send and Resend are copy; Countdown defaults to 3s.
	Placeholder, Send, Resend string
	Countdown                 time.Duration
}

// VerifyField has a send button with a countdown.
func VerifyField(label string, code *string, o VerifyFieldOptions) ui.Element {
	c := ui.Current()
	if code == nil {
		panic("input: VerifyField needs a code")
	}
	if o.Send == "" {
		o.Send = "Send code"
	}
	if o.Resend == "" {
		o.Resend = "Resend in"
	}
	if o.Countdown == 0 {
		o.Countdown = 3 * time.Second
	}
	if o.Countdown < 0 {
		panic("input: VerifyField countdown must be positive")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sent := ui.Local(root, "sent", func() bool { return false })
	due := ui.Local(root, "due", func() time.Time { return time.Time{} })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInput(code).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			changed(root, in)
			remaining := 0
			if *sent {
				// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
				left := due.Sub(c.Now())
				if left <= 0 {
					*sent = false
				} else {
					remaining = int(math.Ceil(left.Seconds()))
					next := left % time.Second
					if next == 0 {
						next = time.Second
					}
					// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
					c.After(next)
				}
			}
			label := o.Send
			if *sent {
				label = fmt.Sprintf("%s %ds", o.Resend, remaining)
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			button := ui.ButtonBase().Label(label).Disabled(*sent).Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
			kit.Press(button).Children(func() { ui.Text(label).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{}) })
			kit.Click(button, sound.Send, func() {
				*sent = true
				*due = c.Now().Add(o.Countdown)
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(o.Countdown)
				root.SetChanged()
				kit.Log("VerifyField", "sent")
			})
		})
	})
}
