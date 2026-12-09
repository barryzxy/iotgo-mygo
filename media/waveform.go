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

// Waveform draws a clip's levels; the played part is tinted. played reads the
// share played, from 0 to 1, so the tint follows a clip running.
func Waveform(label string, levels []float64, played func() float64, o WaveformOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(levels) == 0 || played == nil {
		panic(fmt.Sprintf("media: Waveform %q needs a label, levels and played from 0 to 1", label))
	}
	// 校验问的是「传进来的这个函数眼下给不给得出 0..1」，取一次走 Untrack：装配体里
	// 直接调用会被 1.0 记成「读一次就再也不跟」，而往后跟着播放走的是下面那条补间。
	if p0 := ui.Untrack(played); !(p0 >= 0 && p0 <= 1) {
		panic(fmt.Sprintf("media: Waveform %q needs a label, levels and played from 0 to 1", label))
	}
	for _, v := range levels {
		if !(v >= 0 && v <= 1) {
			panic(fmt.Sprintf("media: Waveform %q levels must be from 0 to 1", label))
		}
	}
	t := ui.Untrack(c.Theme)
	size("Waveform", label, &o.Height, t.Space(16))
	box := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Role(ui.RoleMeter).Label(label).Range(0, 1, played)
	// 条子一起长出来，再随已播放的比例换色：两个量都在这里造一次，绘制时只读。
	g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	p := ui.AnimateTo(func() float32 { return float32(played()) }, ui.Snappy)
	n := len(levels)
	repaintOn(box, g, p)
	return box.Draw(kit.Inside(0, func(pt *ui.Painter, r ui.Rect) {
		settling(pt, g, p)
		w, grown, done := r.W/float32(n), g.Get(), p.Get()
		for i, v := range levels {
			ink := s.Palette.TextMuted.Alpha(0.35)
			if (float32(i)+0.5)/float32(n) <= done {
				ink = s.Palette.Accent
			}
			bh := max(t.Space(0.5), float32(v)*r.H*grown)
			pt.Fill(ui.Rect{X: r.X + float32(i)*w + w*0.2, Y: r.Y + (r.H-bh)/2, W: w * 0.6, H: bh}, ink, w*0.3)
		}
	}))
}
