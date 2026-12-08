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

// EnergyOptions word the chart; Labels name each bar.
type EnergyOptions struct {
	Title, Unit, Peak string
	Labels            []string
}

// Energy charts energy use per period; hover reads a bar.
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
	// hovered is the bar under the cursor, -1 for none; the footer readout follows it.
	hovered := ui.NewSignal(-1)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("zap", o.Title, func() {
			// A bounded chip: long labels truncate, the title keeps room.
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
					h := ui.AnimateTo(func() float32 { return float32(v / top) }, ui.Smooth)
					base := s.Palette.Accent
					if i == peak {
						base = s.Palette.Warning
					}
					col.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bh := max(t.Space(0.5), r.H*h.Get()*grow.Get())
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
				// Footer reads the hovered bar, or the whole day when nothing is under it.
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
