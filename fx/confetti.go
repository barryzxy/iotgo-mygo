package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// Confetti bursts falling, spinning pieces over content when run changes.
func Confetti(run *ui.Signal[uint64], content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	k := burst(run, 1600*time.Millisecond, func(v uint64) {
		sound.Play(sound.Pop)
		kit.Log("Confetti", "burst", "run", v)
	})
	cols := palette(t)
	w, h := t.Space(1.5), t.Space(0.75)
	const n = 40
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		f := k(p)
		if f >= 1 {
			return
		}
		for i := range n {
			vx, vy := (rnd(i, 1)-0.5)*r.W*1.2, -(0.3+0.5*rnd(i, 2))*r.H*2
			x := r.X + r.W/2 + vx*f
			y := r.Y + r.H*0.4 + vy*f + 2*r.H*f*f
			turn := 720 * f * (rnd(i, 3) - 0.5) * 2
			col := cols[i%len(cols)].Alpha(1 - f*f*f)
			p.Transform(ui.Rotation(turn).Around(x, y), func() { p.Fill(ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}, col, 0) })
		}
	})).Children(content)
}
