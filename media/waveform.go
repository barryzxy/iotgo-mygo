package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaveformOptions tune a Waveform.
type WaveformOptions struct {
	// Height of the bars; zero gives the default.
	Height float32
}

// Waveform draws a clip's levels; the played part is tinted.
func Waveform(label string, levels []float64, played float64, o WaveformOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(levels) == 0 || !(played >= 0 && played <= 1) {
		panic(fmt.Sprintf("media: Waveform %q needs a label, levels and played from 0 to 1", label))
	}
	for _, v := range levels {
		if !(v >= 0 && v <= 1) {
			panic(fmt.Sprintf("media: Waveform %q levels must be from 0 to 1", label))
		}
	}
	t := c.Theme()
	size("Waveform", label, &o.Height, t.Space(16))
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Role(ui.RoleMeter).Label(label).Range(0, 1, played)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	g := box.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	p := box.AnimateTo("played", float32(played), ui.Snappy)
	n := len(levels)
	return box.Draw(kit.Inside(0, func(pt *ui.Painter, r ui.Rect) {
		w := r.W / float32(n)
		for i, v := range levels {
			ink := s.Palette.TextMuted.Alpha(0.35)
			if (float32(i)+0.5)/float32(n) <= p {
				ink = s.Palette.Accent
			}
			bh := max(t.Space(0.5), float32(v)*r.H*g)
			pt.Fill(ui.Rect{X: r.X + float32(i)*w + w*0.2, Y: r.Y + (r.H-bh)/2, W: w * 0.6, H: bh}, ink, w*0.3)
		}
	}))
}
