package devtools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CPUOptions word the card; Core and Average are formats.
type CPUOptions struct{ Title, Core, Average string }

// CPU shows each core's load as a bar.
func CPU(cores []float64, o CPUOptions) ui.Element {
	c := ui.Current()
	if len(cores) == 0 {
		panic("devtools: CPU needs cores")
	}
	var total float64
	for i, v := range cores {
		if !finite(v) || v < 0 || v > 1 {
			panic(fmt.Sprintf("devtools: CPU core %d load %v is outside 0..1", i, v))
		}
		total += v
	}
	def(&o.Title, "CPU")
	def(&o.Core, "%d")
	def(&o.Average, "%d%% average")
	t := ui.Untrack(c.Theme)
	pct := func(v float64) int { return int(math.Round(v * 100)) }
	ink := func(v float64) s.Color {
		switch {
		case v >= 0.9:
			return s.Palette.Danger
		case v >= 0.7:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	avg := total / float64(len(cores))
	cell, gap := t.Space(8), t.Space(1.5)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("cpu", o.Title, func() { kit.Chip(fmt.Sprintf(o.Average, pct(avg)), ink(avg)) })
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
		seen := view.LayoutBounds().W
		kit.Settle(view, []float32{seen}, func() []float32 { return []float32{view.LayoutBounds().W} })
		view.Children(func() {
			row := ui.Row().Style(s.Width(max(seen, float32(len(cores))*(cell+gap)-gap+t.Space(8))), s.Gap(gap), s.Padding(t.Space(4)))
			row.Children(func() {
				for i, v := range cores {
					col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Gap(t.Space(1)), s.Align(s.Center))
					kit.Stagger(row, col, i).Children(func() {
						kit.Numeric(fmt.Sprintf("%d%%", pct(v))).Style(s.FontSize(t.Rem(0.62)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(24)), s.Radius(t.Radius*0.6), s.Background(s.Palette.SurfaceHover))
						h := ui.AnimateTo(func() float32 { return float32(v) }, ui.Smooth)
						tone := ink(v)
						bar.Draw(kit.Inside(t.Radius*0.6, func(p *ui.Painter, r ui.Rect) {
							// 高度是动画读数：Draw 里用 Peek，靠 follow 重画。
							got := h.Peek()
							p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*(1-got), W: r.W, H: r.H * got}, tone, t.Radius*0.6)
						}))
						follow(bar, h)
						kit.Muted(fmt.Sprintf(o.Core, i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.62)), s.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
