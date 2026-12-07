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
	t := c.Theme()
	inks := [3]s.Color{s.Palette.Danger, s.Palette.Success, s.Palette.Accent}
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(5)), s.Align(s.Center), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		size := t.Space(32)
		rings3 := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true))
		var shares [3]float32
		for i, r := range rings {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := rings3.Keyframes(i, []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(i) * 150 * time.Millisecond})
			// At most two laps show.
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			shares[i] = grow * rings3.AnimateTo([2]int{i, 1}, float32(min(2, float64(r.Value)/float64(r.Goal))), ui.Smooth)
		}
		rings3.Draw(kit.Inside(0, func(p *ui.Painter, b ui.Rect) {
			w := size * 0.11
			cx, cy := b.X+b.W/2, b.Y+b.H/2
			for i := range 3 {
				rr := b.W/2 - w/2 - float32(i)*(w+t.Space(0.75))
				p.StrokePath(ring(cx, cy, rr), w, inks[i].Alpha(0.18))
				first := min(1, shares[i])
				if first > 0 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, first), w, inks[i])
				}
				if lap := shares[i] - 1; lap > 0 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, lap), w, inks[i].Mix(t.Text, 0.25))
				}
			}
		}))
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		legend := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(3)))
		legend.Children(func() {
			for i, r := range rings {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
				kit.Stagger(legend, row, i).Children(func() {
					// TODO(mygo 1.0): .Background(inks[i]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(inks[i]))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(r.Label).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(inks[i]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf(o.Of, number(r.Value), number(r.Goal), r.Unit)).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(inks[i]), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					})
				})
			}
		})
	})
	return root
}
