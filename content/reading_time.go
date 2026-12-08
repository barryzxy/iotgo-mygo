package content

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadingTimeOptions set the pace and copy; zero WPM is 230.
type ReadingTimeOptions struct {
	WPM int
	// Progress is the share read; above 0 shows Left.
	Progress   float32
	Read, Left string
}

// ReadingTime shows the minutes a text takes to read.
func ReadingTime(words int, o ReadingTimeOptions) ui.Element {
	c := ui.Current()
	def(&o.Read, "%d min read")
	def(&o.Left, "%d min left")
	if o.WPM == 0 {
		o.WPM = 230
	}
	p := float64(o.Progress)
	if words < 0 || words > 10_000_000 || o.WPM < 50 || o.WPM > 1000 || math.IsNaN(p) || p < 0 || p > 1 {
		panic(fmt.Sprintf("content: ReadingTime needs 0 to 10M words, 50 to 1000 wpm and progress 0 to 1, got %d, %d, %v", words, o.WPM, p))
	}
	mins := max(1, (words+o.WPM-1)/o.WPM)
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill)).Role(ui.RoleStatus)
	seen := root.LayoutBounds().W
	kit.Settle(root, []float32{seen}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// Texts share what the gauge, padding and dot leave.
	room := t.Space(40)
	if seen > 0 {
		room = max(t.Space(6), seen-t.Space(14))
	}
	if o.Progress > 0 {
		room /= 2
	}
	return root.Children(func() {
		pill := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(1)), s.Radius(999), s.Background(s.Palette.
			SurfaceHover), s.MinWidth(0))
		pill.Children(func() {
			gauge := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.Accent))
			// 进场的弧读的是动画读数；读数留在函数里，绘制时才算得对。
			share := ui.AnimateTo(func() float32 { return o.Progress }, ui.Smooth).Get
			gauge.Draw(func(pt *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(0.5)
				pt.StrokePath(ring(cx, cy, rad), t.Space(0.5), s.Palette.Border)
				if got := share(); got > 0.001 {
					pt.StrokePath(arc(cx, cy, rad, 0, 360*got), t.Space(0.5), s.Palette.Accent)
				}
			})
			// 弧是画出来的、不是样式：它一动就请这个框重画一帧。
			ui.Effect(func() { share(); gauge.Repaint() })
			gauge.Children(func() { glyph("clock", 12) })
			ui.Textf(o.Read, mins).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(room), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
			if o.Progress > 0 {
				left := int(math.Ceil(float64(mins) * (1 - p)))
				dot()
				ui.Textf(o.Left, left).Style(s.FontSize(t.Rem(0.76)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxWidth(room), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{})
			}
		})
	})
}
