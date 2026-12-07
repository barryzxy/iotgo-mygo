package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Highlight sweeps a marker behind its text.
func Highlight(text string) ui.Element {
	root := ui.Box().Style(s.AlignSelf(s.Start))
	// 荧光从左扫过，是一次性入场：相位由绘制自算，扫完就不再索要帧。
	sweep := kit.Ramp(200*time.Millisecond, ui.EaseOut)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if k := sweep(p); k > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.35, W: r.W * k, H: r.H * 0.65}, s.Palette.Warning.Alpha(0.35), 0)
		}
	})
	return root.Children(func() { ui.Text(text) })
}
