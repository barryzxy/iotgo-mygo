package feedback

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlocksLoader is a three by three grid whose cells dip from corner to corner,
// each shrinking and dimming as its turn passes. The wave travels along the
// anti-diagonal, so the eye follows a sweep instead of a single spinner.
func BlocksLoader(label string) ui.Element {
	if label == "" {
		panic("feedback: BlocksLoader needs a label")
	}

	const n, pitch, cell = 3, 10.5, 5.5
	size := float32(n) * pitch
	return ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		now := float64(p.Now().UnixMilli()) / 1000
		for y := range n {
			for x := range n {
				ph := math.Mod(now*0.9-float64(x+y)*0.12+100, 1)
				dip := math.Max(0, math.Sin(ph*2*math.Pi))
				s := float32(cell * (1 - 0.45*dip))
				cx := r.X + float32(x)*pitch + cell/2
				cy := r.Y + float32(y)*pitch + cell/2
				p.Fill(ui.Rect{X: cx - s/2, Y: cy - s/2, W: s, H: s}, style.Palette.Text.Alpha(1-0.35*float32(dip)), 1.8)
			}
		}
	})
}
