package mail

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallScreenOptions word the end button and status lines.
type CallScreenOptions struct{ End, Live, Ended string }

// CallScreen shows caller and timer; end cues Close.
func CallScreen(caller string, started time.Time, ended *bool, o CallScreenOptions) ui.Element {
	c := ui.Current()
	if caller == "" || started.IsZero() || started.After(c.Now()) || ended == nil {
		panic(fmt.Sprintf("mail: CallScreen %q needs a past start and state", caller))
	}
	def(&o.End, "End")
	def(&o.Live, "Connected")
	def(&o.Ended, "Call ended")
	t := ui.Untrack(c.Theme)
	paper, ink := style.Palette.Text, style.Palette.Background
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(6), t.Space(4)), style.Radius(t.Radius), style.Background(paper), style.TextColor(ink)).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	live := ptrBool(ended)
	// A call ended from the far side is a host write, not a click: the
	// loop below reads the flag on the frame clock, as a 1.0 view runs no
	// pass to notice it. It stops itself the moment the flag is set, so an
	// ended call leaves nothing asking for frames.
	ui.OnFrame(func(ui.Frame) bool {
		if live.Peek() {
			return false
		}
		if *ended {
			live.Set(true)
			return false
		}
		return true
	})
	// elapsed is where the clock stood at the last whole second. 1.0 has no view
	// to run every frame, so the timer is a chain of one-shot c.After calls: each
	// one records the second and asks for the next. An ended call stops asking,
	// which leaves the time standing where it stopped.
	elapsed := ui.NewSignal(c.Now().Sub(started).Truncate(time.Second))
	var tick func()
	tick = func() {
		c.After(time.Second-c.Now().Sub(started)%time.Second, func() {
			if live.Peek() {
				return
			}
			elapsed.Set(c.Now().Sub(started).Truncate(time.Second))
			tick()
		})
	}
	if !live.Peek() {
		tick()
	}
	// The halo pulses only while the call runs: ui.Loop asks for frames for as
	// long as it moves, so an ended call stops it rather than let it spin.
	pulse := ui.Loop(1600*time.Millisecond, ui.EaseOut)
	if live.Peek() {
		ui.Watch(live.Get, func(v, _ bool) {
			if v {
				pulse.Stop()
			}
		})
	} else {
		pulse.Stop()
	}
	root.Children(func() {
		halo := ui.Box().Style(style.Width(t.Space(28)), style.Height(t.Space(28))).Style(style.Align(style.Center), style.Justify(style.Center))
		halo.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			if live.Peek() {
				return
			}
			phase := pulse.Peek()
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			rad := t.Space(10) + (r.W/2-t.Space(10))*phase
			p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, style.Palette.Success.Alpha(0.35*(1-phase)), rad)
		}))
		halo.Children(func() { avatar(caller, 20) })
		ui.Text(caller).Style(style.FontSize(t.Rem(1.1)), style.FontWeight(style.Bold))
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(t.Space(1.5)), style.Height(t.Space(1.5))).Style(style.Radius(999), style.Background(func() style.Color {
				if live.Get() {
					return style.Palette.Danger
				}
				return style.Palette.Success
			}))
			ui.Text(func() string {
				if live.Get() {
					return o.Ended
				}
				return o.Live
			}).Style(style.FontSize(t.Rem(0.78)), style.TextColor(ink.Alpha(0.75))).ContentTransition(ui.ContentTransition{})
		})
		kit.Numeric(func() string { return clock(elapsed.Get()) }).Style(style.FontSize(t.Rem(1.4)), style.FontWeight(style.Bold), style.Padding(t.Space(1), 0, t.Space(3), 0))
		end := roundAction(o.End, "phone-off", style.Palette.Danger, style.Palette.AccentText).Disabled(live.Get)
		end.OnClick(func() {
			if live.Peek() {
				return
			}
			seconds := elapsed.Peek()
			live.Set(true)
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("CallScreen", "ended", "seconds", int64(seconds.Seconds()))
		})
	})
	return root
}

// clock formats a length as mm:ss or h:mm:ss.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}
