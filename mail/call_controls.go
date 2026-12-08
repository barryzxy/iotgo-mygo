package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallState is the state of call controls.
type CallState struct {
	Muted, Video, Sharing, Ended bool
}

// CallControlsOptions are the call control labels.
type CallControlsOptions struct{ Mute, Video, Share, End string }

// CallControls toggles call controls; cue Toggle.
func CallControls(state *CallState, o CallControlsOptions) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("mail: CallControls needs state")
	}
	def(&o.Mute, "Mute")
	def(&o.Video, "Video")
	def(&o.Share, "Share")
	def(&o.End, "End")
	t := ui.Untrack(c.Theme)
	muted, video, sharing, ended := ptrBool(&state.Muted), ptrBool(&state.Video), ptrBool(&state.Sharing), ptrBool(&state.Ended)
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(5)), s.Justify(s.Center), s.Padding(t.Space(3), t.Space(4)))
	root.Children(func() {
		quiet := s.Palette.SurfaceHover
		controls := []struct {
			label, on, off string
			value          *ui.Signal[bool]
			ink            s.Color
			alarm          func() bool
		}{
			{o.Mute, "mic-off", "mic", muted, s.Palette.Danger, muted.Get},
			{o.Video, "video", "video-off", video, s.Palette.Danger, func() bool { return !video.Get() }},
			{o.Share, "monitor-up", "monitor-up", sharing, s.Palette.Accent, sharing.Get},
		}
		for i, control := range controls {
			// A control's face (mark, tint, disabled) is decided per state, so the
			// button is made again when that state moves: the key keeps its node, and
			// with it the press and check animations.
			ui.Dynamic(func() {
				on := control.value.Get()
				mark, bg, ink := control.off, quiet, s.Palette.Text
				if on {
					mark = control.on
				}
				if control.alarm() {
					bg, ink = control.ink.Alpha(0.14), control.ink
				}
				b := roundAction(control.label, mark, bg, ink).Checked(on).Disabled(ended.Get()).Key(i)
				b.OnClick(func() {
					if ended.Peek() {
						return
					}
					control.value.Set(!control.value.Peek())
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CallControls", "toggled", "control", i, "on", control.value.Peek())
				})
			})
		}
		ui.Dynamic(func() {
			end := roundAction(o.End, "phone-off", s.Palette.Danger, s.Palette.AccentText).Disabled(ended.Get())
			end.OnClick(func() {
				if ended.Peek() {
					return
				}
				ended.Set(true)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("CallControls", "ended")
			})
		})
	})
	return root
}
