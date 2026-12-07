package feedback

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PixelLoader is a disc of tiny pixels rippling outward from the centre.
// Each cell brightens as the wave front crosses it and fades back, so the
// whole thing reads as a pulse leaving the middle rather than a spinner.
func PixelLoader(label string) ui.Element {
	if label == "" {
		panic("feedback: PixelLoader needs a label")
	}

	const n, pitch, px = 13, 3.6, 2
	size := float32(n) * pitch
	return ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		now := float64(p.Now().UnixMilli()) / 1000
		phase := math.Mod(now*1.1, 1)
		for y := range n {
			for x := range n {
				dx, dy := float64(x)-6, float64(y)-6
				d := math.Hypot(dx, dy)
				if d > 6.4 {
					continue
				}
				wave := d*0.14 - phase
				wave -= math.Floor(wave)
				k := float32(math.Pow(math.Max(0, 1-wave*3.2), 2))
				p.Fill(ui.Rect{X: r.X + float32(x)*pitch, Y: r.Y + float32(y)*pitch, W: px, H: px}, s.Palette.Text.Alpha(0.18+0.82*k), 0.4)
			}
		}
	})
}
