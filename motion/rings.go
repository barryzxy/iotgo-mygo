package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RingsOptions tune a Rings.
type RingsOptions struct {
	Count int
}

// Rings sends fading rings out from a center.
func Rings(o RingsOptions) ui.Element {
	if o.Count < 0 {
		panic("motion: Rings needs a positive Count")
	}
	if o.Count == 0 {
		o.Count = 3
	}
	t := ui.Untrack(ui.Current().Theme)
	d := t.Space(16)
	spin := ui.Loop(2400*time.Millisecond, ui.Linear)
	root := ui.Box().Style(s.Width(d), s.Height(d), s.NoShrink(true))
	// Draw 不跟信号：effect 盯着循环进度，动一格就重画一格。
	ui.Effect(func() { _ = spin.Get(); root.Repaint() })
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		k := float64(spin.Peek())
		for i := range o.Count {
			f := float32(math.Mod(k+float64(i)/float64(o.Count), 1))
			var ring ui.Path
			p.StrokePath(ring.Circle(r.X+r.W/2, r.Y+r.H/2, f*r.W/2), t.Space(0.5), s.Palette.Accent.Alpha(1-f))
		}
	})
}
