package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Abbr is dotted text with a full-term tooltip.
func Abbr(abbr, full string) ui.Element {
	root := ui.Box().Style(s.AlignSelf(s.Start)).Tooltip(full)
	// 虚线的淡入是一次性入场相位，只在绘制里用，交给 kit.Ramp 按帧自算，不再挂元素关键帧。
	dots := kit.Ramp(160*time.Millisecond, ui.EaseOut)
	root.DrawOver(func(painter *ui.Painter, r ui.Rect) {
		a := dots(painter)
		for x := r.X; x < r.X+r.W; x += 3 {
			painter.Fill(ui.Rect{X: x, Y: r.Y + r.H - 1, W: 1, H: 1}, s.Palette.TextMuted.Alpha(a), 0.5)
		}
	})
	return root.Children(func() { ui.Text(abbr) })
}
