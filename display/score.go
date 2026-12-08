package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScoreOptions tune a Score.
type ScoreOptions struct {
	// Max is the full ring; zero is 100.
	Max float64
}

// Score draws a number ring to its value.
func Score(value func() float64, o ScoreOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 100
	}
	max := o.Max
	ui.Effect(func() {
		v := value()
		if !finite(v) || !finite(max) || max <= 0 || v < 0 || v > max {
			panic("display: Score value must fit Max")
		}
	})
	t := ui.Untrack(c.Theme)
	locale := formatLocale()
	shown := ui.AnimateTo(func() float32 { return float32(value() / max) }, ui.Snappy)
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(t.Space(16)), s.Height(t.Space(16)))
	// Draw 不跟信号：由 Effect 去读 shown 并在它动时要点重画，画的那一段只用 Peek
	// 取当前值，否则数值变了环却不重绘。
	ui.Effect(func() {
		shown.Get()
		root.Repaint()
	})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := (r.W - t.Space(1)) / 2
		ring := (&ui.Path{}).Circle(r.X+r.W/2, r.Y+r.H/2, radius)
		p.StrokePath(ring, t.Space(0.5), s.Palette.Border)
		if v := shown.Peek(); v > 0 {
			p.StrokePath(ring.Trim(0, v), t.Space(0.5), s.Palette.Accent)
		}
	})
	return root.Children(func() {
		kit.Numeric(func() string { return formatNumberLocale(locale, value()) }).Style(s.FontWeight(s.Bold))
	})
}
