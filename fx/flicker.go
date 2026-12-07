package fx

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dips are the loop's dim spans: from, to, brightness.
var dips = [...][3]float32{{0.1, 0.12, 0.2}, {0.14, 0.16, 0.5}, {0.6, 0.62, 0.3}}

// Flicker shows text dimming in bursts like a failing sign.
func Flicker(text string) ui.Element {
	sp := headline(text)
	e := filled(sp)
	start := mounted()
	// 相位由 Painter 逐帧算（见 helpers.go）：亮度挂在 span 自己的属性上，1.0 的 ui.Span
	// 没有 Color 字段。每帧从原始 span 复制一份再上色，免得 style.Of 逐层叠加。
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		k, lit := phase(p, start, 4*time.Second), float32(1)
		for _, d := range dips {
			if k >= d[0] && k < d[1] {
				lit = d[2]
			}
		}
		cur := sp
		cur.Style = style.Of(sp.Style, style.TextColor(style.Palette.Accent.Alpha(lit)))
		p.RichText(r.X, r.Y, 0, cur)
	})
}
