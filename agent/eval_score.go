package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EvalCheck is one scored check of an EvalScore.
type EvalCheck struct {
	Name        string
	Score, Pass float64
}

// EvalScoreOptions word the passed count.
type EvalScoreOptions struct {
	Passed string
}

// EvalScore shows scores per check with pass marks.
func EvalScore(label string, checks []EvalCheck, o EvalScoreOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(checks) == 0 {
		panic(fmt.Sprintf("agent: EvalScore %q needs a label and checks", label))
	}
	passed := 0
	for _, k := range checks {
		if k.Name == "" || !(k.Score >= 0 && k.Score <= 1) || !(k.Pass >= 0 && k.Pass <= 1) {
			panic(fmt.Sprintf("agent: EvalScore %q check %q needs values from 0 to 1", label, k.Name))
		}
		if k.Score >= k.Pass {
			passed++
		}
	}
	def(&o.Passed, "%d of %d passed")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleList).Label(label)
	g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	g.Play([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	return root.Children(func() {
		all := passed == len(checks)
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
			ink := s.Palette.Warning
			if all {
				ink = s.Palette.Success
			}
			kit.Numeric(fmt.Sprintf(o.Passed, passed, len(checks))).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)))
		})
		for i, k := range checks {
			ok := k.Score >= k.Pass
			ink, glyph := s.Palette.Danger, "circle-x"
			if ok {
				ink, glyph = s.Palette.Success, "circle-check"
			}
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleListItem).Label(k.Name)
			kit.Arrive(row, s.Transform{Y: t.Space(1)}, time.Duration(i)*40*time.Millisecond)
			fill := ui.AnimateTo(func() float32 { return float32(k.Score) }, ui.Smooth)
			row.Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ink))
				ui.Text(k.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(t.Space(34)), s.NoShrink(true), s.SingleLine(true))
				track := ui.Box().Style(s.Grow(1), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
				track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					if w := fill.Get() * g.Get(); w > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, ink, 999)
					}
					x := r.X + r.W*float32(k.Pass)
					p.Fill(ui.Rect{X: x - 1, Y: r.Y, W: 2, H: r.H}, s.Palette.Text, 0)
				}))
				kit.Numeric(fmt.Sprintf("%.2f", k.Score)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(t.Space(10)), s.NoShrink(true))
			})
		}
	})
}
