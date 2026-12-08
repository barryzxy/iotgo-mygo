package health

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ring is one activity goal; past Goal it laps.
type Ring struct {
	Label, Unit string
	Value, Goal int
}

// ActivityRingsOptions word the legend; Of takes value, goal and unit.
type ActivityRingsOptions struct{ Of string }

// ActivityRings closes three nested rings toward their goals.
func ActivityRings(rings [3]Ring, o ActivityRingsOptions) ui.Element {
	c := ui.Current()
	labels := make([]string, 3)
	for i, r := range rings {
		if strings.TrimSpace(r.Label) == "" || r.Goal < 1 || r.Value < 0 {
			panic(fmt.Sprintf("health: ActivityRings ring %q needs a label, a goal of 1 or more and a value of 0 or more", r.Label))
		}
		labels[i] = r.Label
	}
	unique("ActivityRings", labels)
	def(&o.Of, "%s / %s %s")
	t := ui.Untrack(c.Theme)
	num := numbers()
	inks := [3]s.Color{s.Palette.Danger, s.Palette.Success, s.Palette.Accent}
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(5)), s.Align(s.Center), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		size := t.Space(32)
		rings3 := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true))
		// 入场进度做一次、绘制里 Peek：1.0 的动画不再挂在元素上，Keyframes 的 Delay 保住
		// 「一圈慢一圈」的错峰。水位来自快照参数，装完就不会再变，无需再套一层补间。
		var grows [3]*ui.Animated
		var fills [3]float32
		for i, r := range rings {
			grows[i] = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(i) * 150 * time.Millisecond})
			// At most two laps show.
			fills[i] = float32(min(2, float64(r.Value)/float64(r.Goal)))
		}
		rings3.Draw(kit.Inside(0, func(p *ui.Painter, b ui.Rect) {
			w := size * 0.11
			cx, cy := b.X+b.W/2, b.Y+b.H/2
			for i := range 3 {
				share := grows[i].Peek() * fills[i]
				rr := b.W/2 - w/2 - float32(i)*(w+t.Space(0.75))
				p.StrokePath(ring(cx, cy, rr), w, inks[i].Alpha(0.18))
				first := min(1, share)
				if first > 0 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, first), w, inks[i])
				}
				if lap := share - 1; lap > 0 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, lap), w, inks[i].Mix(t.Text, 0.25))
				}
			}
		}))
		// Draw 不跟踪：入场那 900ms 由 Effect 读一次动画索要重绘，跑完值不再变也就不再要帧。
		ui.Effect(func() {
			for i := range 3 {
				grows[i].Get()
			}
			rings3.Repaint()
		})
		legend := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(3)))
		legend.Children(func() {
			for i, r := range rings {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
				kit.Stagger(legend, row, i).Children(func() {
					ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(inks[i]))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						kit.Muted(r.Label).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						kit.Numeric(fmt.Sprintf(o.Of, num(r.Value), num(r.Goal), r.Unit)).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(inks[i]), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					})
				})
			}
		})
	})
	return root
}
