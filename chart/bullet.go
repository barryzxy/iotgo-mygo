package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// BulletOptions tune a Bullet.
type BulletOptions struct {
	// Bands are rising range tops behind the bar.
	Bands []float64
	// Format prints values; Target names the mark.
	Format, Target string
}

// Bullet sets a bar against a target and ranges.
func Bullet(label string, value, target float64, o BulletOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chart: Bullet needs a label")
	}
	finite("Bullet", label, append([]float64{value, target}, o.Bands...)...)
	top := max(value, target, 0)
	for i, b := range o.Bands {
		if b <= 0 || (i > 0 && b <= o.Bands[i-1]) {
			panic(fmt.Sprintf("chart: Bullet %q bands must rise above zero", label))
		}
		top = max(top, b)
	}
	if value < 0 || target < 0 || top == 0 {
		panic(fmt.Sprintf("chart: Bullet %q values must be zero or more, one above", label))
	}
	def(&o.Format, "%g")
	def(&o.Target, "target")
	t := ui.Untrack(c.Theme)
	x := mc.NewLinear(0, top).Nice(4)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Bottom: x.Ticks(4)}, t.Space(14), func(area ui.Element) {
			// The value bar rises from the scale's zero, so its rect is read
			// again while the growth runs: a rect made once would freeze at
			// zero. The spring goes with it — a transition on a size that
			// already moves every frame only fights the keyframes.
			g := growth()
			lo := 0.0
			for i, b := range o.Bands {
				mc.Rect(x.Span(lo, b), mc.Span{Lo: 0, Hi: 1}).Style(s.Background(s.Palette.TextMuted.Alpha(0.08 + 0.08*float32(len(o.Bands)-i))))
				lo = b
			}
			tip := fmt.Sprintf("%s: "+o.Format+", %s "+o.Format, label, value, o.Target, target)
			ui.Box().Style(s.Dynamic(func() s.Attr {
				return mc.RectStyle(grown(g, x, 0, value)(), mc.Span{Lo: 0.3, Hi: 0.7})
			})).Style(s.Radius(t.Radius/2), s.Background(s.Palette.Accent)).
				Label(tip).Tooltip(tip).Key("bar")
			mc.Rect(x.Span(target, target), mc.Span{Lo: 0.15, Hi: 0.85}).Style(s.MinWidth(3), s.Background(s.Palette.Text), spring)
		})
	})
}
