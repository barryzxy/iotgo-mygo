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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(5)), s.Justify(s.Center), s.Padding(t.Space(3), t.Space(4)))
	root.Children(func() {
		quiet := s.Palette.SurfaceHover
		controls := []struct {
			label, on, off string
			value          *bool
			ink            s.Color
			alarm          bool
		}{
			{o.Mute, "mic-off", "mic", &state.Muted, s.Palette.Danger, state.Muted},
			{o.Video, "video", "video-off", &state.Video, s.Palette.Danger, !state.Video},
			{o.Share, "monitor-up", "monitor-up", &state.Sharing, s.Palette.Accent, state.Sharing},
		}
		for i, control := range controls {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			mark, bg, ink := control.off, quiet, s.Palette.Text
			if *control.value {
				mark = control.on
			}
			if control.alarm {
				bg, ink = control.ink.Alpha(0.14), control.ink
			}
			b := roundAction(control.label, mark, bg, ink).Checked(*control.value).Disabled(state.Ended)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if !state.Ended {
					*control.value = !*control.value
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CallControls", "toggled", "control", i, "on", *control.value)
				}
			})
		}
		end := roundAction(o.End, "phone-off", s.Palette.Danger, s.Palette.AccentText).Disabled(state.Ended)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		end.OnClick(func() {
			if !state.Ended {
				state.Ended = true
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("CallControls", "ended")
			}
		})
	})
	return root
}
