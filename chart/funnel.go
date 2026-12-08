package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FunnelOptions tune a Funnel.
type FunnelOptions struct {
	// Format prints a value; Rate takes a stage's percent kept.
	Format, Rate string
}

// Funnel narrows stages by value, each with its rate kept.
func Funnel(label string, names []string, vs []float64, at *int, o FunnelOptions) ui.Element {
	c := ui.Current()
	values("Funnel", label, names, vs)
	for _, v := range vs {
		if v < 0 {
			panic(fmt.Sprintf("chart: Funnel %q values must not be negative", label))
		}
	}
	if vs[0] == 0 {
		panic(fmt.Sprintf("chart: Funnel %q first stage must be above zero", label))
	}
	chosen("Funnel", label, at, len(names))
	picked := sel(at)
	def(&o.Format, "%g")
	def(&o.Rate, "%.0f%%")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleList).Label(label)
	g := growth()
	return root.Children(func() {
		for i, v := range vs {
			rate := ""
			if i > 0 && vs[i-1] > 0 {
				rate = fmt.Sprintf(o.Rate, 100*v/vs[i-1])
			}
			tip := fmt.Sprintf("%s: "+o.Format, names[i], v)
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					b := ui.Box().Style(s.Height(t.Space(9)), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center)).Focusable().Label(tip).Tooltip(tip)
					hover := ui.NewSignal(false)
					b.OnHover(hover.Set)
					// The stage's ink follows the choice and the pointer as a
					// binding, the way a mark's does: the view runs once.
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						out := tone(t, 0).Mix(t.Background, 0.12*float32(i))
						if at := picked.Get(); at >= 0 && at != i {
							out = out.Alpha(0.4)
						}
						if hover.Get() {
							out = out.Mix(t.Text, 0.15)
						}
						return out
					}, ui.Snappy).Get))
					w := ui.AnimateTo(func() float32 { return float32(v / vs[0]) }, ui.Snappy)
					// The width is a percentage, so the binding returns a Length: a
					// func() float32 would be read as DIPs.
					b.Style(s.Width(func() s.Length { return s.Percent(100 * g.Get() * w.Get()) })).Children(func() {
						ui.Text(names[i]).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoWrap(true))
					})
					b.OnClick(func() {
						choose(root, picked, i, "Funnel")
					})
				})
				kit.Numeric(rate).Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(12)), s.NoShrink(true), s.TextAlign(s.End))
			})
		}
	})
}
