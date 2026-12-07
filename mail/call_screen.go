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
	t := c.Theme()
	paper, ink := style.Palette.Text, style.Palette.Background
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(6), t.Space(4)), style.Radius(t.Radius), style.Background(paper), style.TextColor(ink)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	frozen := ui.Local(root, "elapsed", func() time.Duration { return c.Now().Sub(started).Truncate(time.Second) })
	wasEnded := ui.Local(root, "wasEnded", func() bool { return *ended })
	elapsed := c.Now().Sub(started).Truncate(time.Second)
	if *ended && !*wasEnded {
		*frozen = elapsed
	}
	*wasEnded = *ended
	if *ended {
		elapsed = *frozen
	}
	if !*ended {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Second - c.Now().Sub(started)%time.Second)
	}
	root.Children(func() {
		halo := ui.Box().Style(style.Width(t.Space(28)), style.Height(t.Space(28))).Style(style.Align(style.Center), style.Justify(style.Center))
		pulse := float32(0)
		if !*ended {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			pulse = halo.Loop("halo", 1600*time.Millisecond, ui.EaseOut)
		}
		halo.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			if *ended {
				return
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			rad := t.Space(10) + (r.W/2-t.Space(10))*pulse
			p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, style.Palette.Success.Alpha(0.35*(1-pulse)), rad)
		}))
		halo.Children(func() { avatar(caller, 20) })
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(caller).Style(style.FontSize(t.Rem(1.1)), style.FontWeight(style.Bold))
		status, mark := o.Live, style.Palette.Success
		if *ended {
			status, mark = o.Ended, style.Palette.Danger
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(t.Space(1.5)), style.Height(t.Space(1.5))).Style(style.Radius(999), style.Background(mark))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(ink.Alpha(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(status).Style(style.FontSize(t.Rem(0.78)), style.TextColor(ink.Alpha(0.75))).ContentTransition(ui.ContentTransition{})
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(clock(elapsed)).Style(style.FontSize(t.Rem(1.4)), style.FontWeight(style.Bold), style.Padding(t.Space(1), 0, t.Space(3), 0))
		end := roundAction(o.End, "phone-off", style.Palette.Danger, style.Palette.AccentText).Disabled(*ended)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		end.OnClick(func() {
			if !*ended {
				*ended = true
				root.SetChanged()
				sound.Play(sound.Close)
				kit.Log("CallScreen", "ended", "seconds", int64(elapsed.Seconds()))
			}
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
