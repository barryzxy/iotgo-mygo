package desktop

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BatteryItemOptions mark charging and format the percent.
type BatteryItemOptions struct {
	Charging bool
	Percent  string
}

// BatteryItem is a menu bar battery with its charge.
func BatteryItem(level float32, o BatteryItemOptions) ui.Element {
	def(&o.Percent, "%d%%")
	share("BatteryItem", o.Percent, level)
	// Never 100 before full, never 0 above empty.
	p := int(math.Round(float64(level) * 100))
	if level < 1 {
		p = min(p, 99)
	}
	if level > 0 {
		p = max(p, 1)
	}
	t := theme()
	ink := t.Text
	switch {
	case o.Charging:
		ink = t.Success
	case level < 0.2:
		ink = t.Danger
	}
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleMeter)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	return root.Children(func() {
		ui.Textf(o.Percent, p).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		cell := ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(3.5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		// 电量与颜色都是装配时的定值：Draw 每帧照画，不需要读信号。
		cell.Draw(func(pt *ui.Painter, r ui.Rect) {
			body := ui.Rect{X: r.X, Y: r.Y, W: r.W - t.Space(0.75), H: r.H}
			pt.Fill(body, t.TextMuted.Alpha(0.5), t.Space(0.75))
			pt.Fill(ui.Rect{X: body.X + 1, Y: body.Y + 1, W: body.W - 2, H: body.H - 2}, t.Background, t.Space(0.5))
			pt.Fill(ui.Rect{X: body.X + 2, Y: body.Y + 2, W: (body.W - 4) * level, H: body.H - 4}, ink, t.Space(0.25))
			pt.Fill(ui.Rect{X: r.X + r.W - t.Space(0.5), Y: r.Y + r.H*0.3, W: t.Space(0.5), H: r.H * 0.4}, t.TextMuted.Alpha(0.5), t.Space(0.25))
		})
		cell.Children(func() {
			if o.Charging {
				kit.Arrive(glyph("zap", t.Space(2.5)).Style(s.TextColor(t.Text)), s.Transform{Scale: 0.5}, 0)
			}
		})
	})
}
