package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Clip holds one note per beat; zero rests.
type Clip struct {
	Notes []float64
	Beat  time.Duration
}

// AudioPlayerOptions tune an AudioPlayer.
type AudioPlayerOptions struct {
	Play, Seek string
}

// AudioPlayer plays a synthesized clip with play, seek and time.
func AudioPlayer(label string, clip Clip, pos *time.Duration, playing *bool, o AudioPlayerOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(clip.Notes) == 0 || clip.Beat <= 0 || playing == nil {
		panic(fmt.Sprintf("media: AudioPlayer %q needs a label, notes, a beat and state", label))
	}
	for _, hz := range clip.Notes {
		if hz != 0 && !(hz >= 20 && hz <= 20000) {
			panic(fmt.Sprintf("media: AudioPlayer %q notes must be 0 or 20–20000 Hz", label))
		}
	}
	total := clip.Beat * time.Duration(len(clip.Notes))
	if pos == nil || *pos < 0 || *pos > total {
		panic(fmt.Sprintf("media: AudioPlayer %q needs a position within the clip", label))
	}
	def(&o.Play, "Play")
	def(&o.Seek, "Position")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Label(label)
	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	beat := ui.Local(root, "beat", func() int { return -1 })
	sing := func() {
		if i := min(int(*pos/clip.Beat), len(clip.Notes)-1); i != *beat {
			*beat = i
			if hz := clip.Notes[i]; hz > 0 {
				sound.PlayNote(hz)
			}
		}
	}
	// track follows *playing whichever control changed it.
	track := func() {
		if advance(root, now, pos, total, playing, "AudioPlayer") {
			*beat = -1
		}
	}
	track()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{}, 0).Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).OnChange(func() {
			root.SetChanged()
			track()
		})
		if *playing {
			sing()
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
			c.AnimationFrame()
		}
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		SeekBar(o.Seek, pos, total, total, SeekBarOptions{Step: clip.Beat}).Style(s.Grow(1)).OnChange(func() {
			root.SetChanged()
			*beat = -1
			if *playing {
				sing()
			}
		})
	})
}
