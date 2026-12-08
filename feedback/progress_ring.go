package feedback

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressRingOptions tune a ProgressRing.
type ProgressRingOptions struct {
	// Format writes the percent; "%.0f%%" when empty.
	Format string
}

// ProgressRing is a circle whose arc draws to the value.
func ProgressRing(label string, value func() float64, o ProgressRingOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: ProgressRing needs a label")
	}
	if o.Format == "" {
		o.Format = "%.0f%%"
	}
	t := ui.Untrack(c.Theme)
	size, w := t.Space(16), t.Space(1.5)
	// Range 收 FloatValue：把 getter 交出去才跟着变，视图体里调一次是白读。
	root := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleProgress).Label(label).
		Range(0, 1, value)
	arc := ui.AnimateTo(func() float32 { return fraction("ProgressRing", value()) }, ui.Smooth)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
		a := arc.Peek()
		var track, fill ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		if a > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, a), w, s.Palette.Accent) })
		}
	})
	// Draw 不跟信号：effect 盯着弧度，动一格就重画一格。
	ui.Effect(func() {
		_ = arc.Get()
		root.Repaint()
	})
	return root.Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, value()*100) }).Style(s.FontWeight(s.Bold))
	})
}
