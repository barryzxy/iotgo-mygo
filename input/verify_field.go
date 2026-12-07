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
	sent := ui.NewSignal[bool](false)
	secs := ui.NewSignal[int](0)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig_code := ptrString(code)
			in := ui.TextInput(sig_code)
			in.Placeholder(o.Placeholder)
			in.Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			wireChanged(root, in, nil)
			// The countdown is a branch shown only while it runs, so the timer is
			// armed once and cancelled when it ends or the field goes; the old
			// code got its tick by re-measuring due every frame.
			ui.Show(sent, func() {
				every(c, time.Second, func() bool {
					left := secs.Peek() - 1
					secs.Set(left)
					if left <= 0 {
						sent.Set(false)
						return false
					}
					return true
				})
			})
			text := func() string {
				if sent.Get() {
					return fmt.Sprintf("%s %ds", o.Resend, secs.Get())
				}
				return o.Send
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			button := ui.ButtonBase()
			button.Label(text)
			button.Disabled(sent)
			button.Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
			kit.Press(button).Children(func() { ui.Text(text).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{}) })
			kit.Click(button, sound.Send, func() {
				secs.Set(int(math.Ceil(o.Countdown.Seconds())))
				sent.Set(true)
				root.SetChanged()
				kit.Log("VerifyField", "sent")
			})
		})
	})
}
