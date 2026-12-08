package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const glyphs = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// MatrixRain drops columns of changing glyphs behind content.
func MatrixRain(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	col, size := t.Space(4), t.Rem(0.75)
	const trail = 8
	// Painter.Text 收的是一份排好版的 text.Layout，不再是字符串加字号；字号在这段生命周期里
	// 不变，样式就提到循环外，每帧只把字形量一次。
	glyph := s.Of(s.FontSize(size))
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 6*time.Second)
		tick := uint32(60 * k)
		span := r.H + trail*size
		for i := range int(r.W / col) {
			head := r.Y + fract(rnd(i, 1)+k*float32(1+int(rnd(i, 2)*2)))*span
			for g := range trail {
				y := head - float32(g)*size
				if y < r.Y-size || y > r.Y+r.H {
					continue
				}
				ch := glyphs[int(rnd(i*trail+g, tick)*float32(len(glyphs)))]
				p.Text(ui.ShapeText(string(ch), glyph, 0), r.X+float32(i)*col+col/4, y, s.Palette.Success.Alpha(1-float32(g)/trail))
			}
		}
	})).Children(content)
}
