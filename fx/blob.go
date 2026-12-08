package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Blob morphs a soft shape behind content.
func Blob(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	const n = 48
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := 2 * math.Pi * float64(phase(p, start, 10*time.Second))
		cx, cy, base := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)*0.32
		var blob ui.Path
		for j := range n {
			a := 2 * math.Pi * float64(j) / n
			d := base * float32(1+0.12*math.Sin(3*a+k)+0.08*math.Sin(5*a-2*k))
			if x, y := cx+d*float32(math.Cos(a)), cy+d*float32(math.Sin(a)); j == 0 {
				blob.MoveTo(x, y)
			} else {
				blob.LineTo(x, y)
			}
		}
		p.FillPathGradient(blob.Close(), ui.LinearGradient{From: s.Palette.Accent.Alpha(0.35), To: s.Palette.Success.Alpha(0.25), Angle: 135})
	})).Children(content)
}
