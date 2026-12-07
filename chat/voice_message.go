package chat

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/media"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceMessageOptions name the actions.
type VoiceMessageOptions struct {
	Play, Pause, Waveform string
}

// VoiceMessage is play, a waveform and the time left.
func VoiceMessage(label string, levels []float64, length time.Duration, playing *bool, o VoiceMessageOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(levels) == 0 || length <= 0 || playing == nil {
		panic(fmt.Sprintf("chat: VoiceMessage %q needs a label, levels, a length and playing", label))
	}
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	def(&o.Waveform, "Waveform")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Width(t.Space(70))).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pos := ui.Local(root, "pos", func() time.Duration { return 0 })
	last := ui.Local(root, "last", func() time.Time { return time.Time{} })
	// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
	switch {
	case !*playing:
		*last = time.Time{}
	case last.IsZero():
		if *pos >= length {
			*pos = 0
		}
		*last = now
	default:
		*pos = min(length, *pos+now.Sub(*last))
		*last = now
		if *pos >= length {
			*playing, *last = false, time.Time{}
			root.SetChanged()
			kit.Log("VoiceMessage", "ended")
		}
	}
	if *playing {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Second - *pos%time.Second)
	}
	name, glyph := o.Play, "play"
	if *playing {
		name, glyph = o.Pause, "pause"
	}
	left := (length - *pos + time.Second - 1) / time.Second * time.Second
	var toggle ui.Element
	root.Children(func() {
		toggle = round(name, glyph)
		media.Waveform(o.Waveform, levels, float64(*pos)/float64(length), media.WaveformOptions{Height: t.Space(8)}).Style(s.Grow(1))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(clock(left)).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
	})
	toggle.OnClick(func() {
		*playing = !*playing
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("VoiceMessage", "playing", *playing)
	})
	return root
}
