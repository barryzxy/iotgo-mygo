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
	t := ui.Untrack(c.Theme)
	acceptedSig, declinedSig := ptrBool(accepted), ptrBool(declined)
	// done rides a binding: the rings stop and both answers grey out the moment
	// either field is set, without the view running again.
	done := func() bool { return acceptedSig.Get() || declinedSig.Get() }
	root := card().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(5), t.Space(4)))
	// The rings ask for frames while they move, so an answered call stops the
	// loop rather than let it spin behind a hidden animation.
	ring := ui.Loop(1500*time.Millisecond, ui.Linear)
	// 起手那一下的应答状态取快照：之后变没变由下面那条 Watch 管，装配期不该挂订阅。
	if ui.Untrack(done) {
		ring.Stop()
	} else {
		ui.Watch(done, func(v, _ bool) {
			if v {
				ring.Stop()
			}
		})
	}
	root.Children(func() {
		rings := ui.Box().Style(s.Width(t.Space(30)), s.Height(t.Space(30))).Style(s.Align(s.Center), s.Justify(s.Center))
		rings.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			if done() {
				return
			}
			phase := ring.Peek()
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for _, lag := range []float32{0, 0.5} {
				k := phase + lag
				if k > 1 {
					k--
				}
				rad := t.Space(8) + (r.W/2-t.Space(8))*k
				var path ui.Path
				path.Circle(cx, cy, rad)
				p.StrokePath(&path, 1.5, s.Palette.Accent.Alpha(0.6*(1-k)))
			}
		}))
		rings.Children(func() { avatar(caller, 16) })
		ui.Text(caller).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold))
		kit.Muted(func() string {
			switch {
			case acceptedSig.Get():
				return o.Accepted
			case declinedSig.Get():
				return o.Declined
			}
			return o.Calling
		}).Style(s.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
		ui.Row().Style(s.Gap(t.Space(12)), s.Padding(t.Space(3), 0, 0, 0)).Children(func() {
			declineBtn := roundAction(o.Decline, "phone-off", s.Palette.Danger, s.Palette.AccentText).Disabled(done)
			accept := roundAction(o.Accept, "phone", s.Palette.Success, s.Palette.AccentText).Disabled(done)
			accept.OnClick(func() {
				if done() {
					return
				}
				acceptedSig.Set(true)
				root.SetChanged()
				sound.Play(sound.Notify)
				kit.Log("IncomingCall", "accepted")
			})
			declineBtn.OnClick(func() {
				if done() {
					return
				}
				declinedSig.Set(true)
				root.SetChanged()
				sound.Play(sound.Notify)
				kit.Log("IncomingCall", "declined")
			})
		})
	})
	return root
}
