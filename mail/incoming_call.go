package mail

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IncomingCallOptions word the answers and status lines.
type IncomingCallOptions struct{ Accept, Decline, Calling, Accepted, Declined string }

// IncomingCall accepts or declines a pulsing call; cue Notify.
func IncomingCall(caller string, accepted, declined *bool, o IncomingCallOptions) ui.Element {
	c := ui.Current()
	if caller == "" || accepted == nil || declined == nil {
		panic(fmt.Sprintf("mail: IncomingCall %q needs caller and state", caller))
	}
	def(&o.Accept, "Accept")
	def(&o.Decline, "Decline")
	def(&o.Calling, "Incoming call")
	def(&o.Accepted, "Call accepted")
	def(&o.Declined, "Call declined")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(5), t.Space(4)))
	root.Children(func() {
		done := *accepted || *declined
		rings := ui.Box().Style(s.Width(t.Space(30)), s.Height(t.Space(30))).Style(s.Align(s.Center), s.Justify(s.Center))
		phase := float32(0)
		if !done {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			phase = rings.Loop("ring", 1500*time.Millisecond, ui.Linear)
		}
		rings.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			if done {
				return
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for _, lag := range []float32{0, 0.5} {
				k := phase + lag
				if k > 1 {
					k--
				}
				rad := t.Space(8) + (r.W/2-t.Space(8))*k
				var ring ui.Path
				ring.Circle(cx, cy, rad)
				p.StrokePath(&ring, 1.5, s.Palette.Accent.Alpha(0.6*(1-k)))
			}
		}))
		rings.Children(func() { avatar(caller, 16) })
		// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(caller).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold))
		status := o.Calling
		switch {
		case *accepted:
			status = o.Accepted
		case *declined:
			status = o.Declined
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(status).Style(s.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .Gap(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(12)), s.Padding(t.Space(3), 0, 0, 0)).Children(func() {
			decline := roundAction(o.Decline, "phone-off", s.Palette.Danger, s.Palette.AccentText).Disabled(done)
			accept := roundAction(o.Accept, "phone", s.Palette.Success, s.Palette.AccentText).Disabled(done)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			accept.OnClick(func() {
				if !done {
					*accepted = true
					root.SetChanged()
					sound.Play(sound.Notify)
					kit.Log("IncomingCall", "accepted")
				}
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			decline.OnClick(func() {
				if !done {
					*declined = true
					root.SetChanged()
					sound.Play(sound.Notify)
					kit.Log("IncomingCall", "declined")
				}
			})
		})
	})
	return root
}
