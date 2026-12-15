package home

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnergyOptions 标注图表；标签为每根条形图命名。
type EnergyOptions struct {
	Title, Unit, Peak string
	Labels            []string
}

// 能耗图表显示每个周期的能耗；将鼠标悬停在图表上即可读取条形图。
func Energy(use []float64, o EnergyOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Energy today")
	def(&o.Unit, "kWh")
	def(&o.Peak, "Peak %s")
	if len(use) < 2 || len(use) > 48 || len(o.Labels) != len(use) {
		panic(fmt.Sprintf("home: Energy %q needs 2 to 48 values, each with a label", o.Title))
	}
	unique("Energy", o.Labels)
	peak, total := 0, 0.0
	for i, v := range use {
		if !(v >= 0 && v <= 1e6) {
			panic(fmt.Sprintf("home: Energy %q value %q must be 0 to 1e6", o.Title, o.Labels[i]))
		}
		if v > use[peak] {
			peak = i
		}
		total += v
	}
	top := math.Max(use[peak], 1e-9)
	t := ui.Untrack(c.Theme)
	kwh := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	// 悬停在光标下方的栏，-1 表示无；页脚读数紧随其后。
	hovered := ui.NewSignal(-1)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("zap", o.Title, func() {
			// 有边界的芯片：长标签被截断，标题保留空间。
			ui.Row().Style(s.MinWidth(0), s.MaxWidth(t.Space(40)), s.Padding(t.Space(0.25), t.Space(2)), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.12))).
				Children(func() {
					ui.Textf(o.Peak, o.Labels[peak]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.MinWidth(0), s.SingleLine(true))
				})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(3))).Children(func() {
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(26)), s.Gap(t.Space(0.75)), s.Align(s.Stretch))
			grow := ui.Keyframes([]ui.Keyframe{
				{At: 0, Value: 0},
				{At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
			})
			chart.Children(func() {
				for i, v := range use {
					col := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Key(i)
					col.OnHover(func(in bool) {
						if in {
							hovered.Set(i)
						} else if hovered.Peek() == i {
							hovered.Set(-1)
						}
					})
					// 柱高由 v / top 一次定下，两者都是装配期量，读数里一个信号也没有；
					// 真正每帧在动的是入场那条 grow，以及下面跟着 hovered 改的墨色。
					h := float32(v / top)
					base := s.Palette.Accent
					if i == peak {
						base = s.Palette.Warning
					}
					col.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bh := max(t.Space(0.5), r.H*h*grow.Get())
						ink := base.Alpha(0.5 + 0.5*unit(hovered.Get() == i))
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bh, W: r.W, H: bh}, ink, t.Space(0.5))
					}))
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				for i, at := range [3]int{0, len(use) / 2, len(use) - 1} {
					align := [3]s.Alignment{s.Start, s.Center, s.End}[i]
					kit.Muted(o.Labels[at]).Style(s.FontSize(t.Rem(0.62)), s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(align), s.SingleLine(true))
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.End), s.Padding(t.Space(2), 0, 0, 0)).Children(func() {
				// 页脚显示鼠标悬停的栏，或在下方没有任何内容时显示全天。
				kit.Numeric(func() string {
					if hv := hovered.Get(); hv >= 0 {
						return kwh(use[hv])
					}
					return kwh(total)
				}).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true))
				ui.Spacer()
				kit.Muted(func() string {
					if hv := hovered.Get(); hv >= 0 {
						return o.Labels[hv]
					}
					return o.Title
				}).Style(s.FontSize(t.Rem(0.74)), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root
}
