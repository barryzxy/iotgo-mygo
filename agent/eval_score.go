package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleList).Label(label)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	g := root.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	return root.Children(func() {
		all := passed == len(checks)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
			ink := s.Palette.Warning
			if all {
				ink = s.Palette.Success
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Passed, passed, len(checks))).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)))
		})
		for i, k := range checks {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(k.Name)
			ok := k.Score >= k.Pass
			ink, glyph := s.Palette.Danger, "circle-x"
			if ok {
				ink, glyph = s.Palette.Success, "circle-check"
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleListItem).Label(k.Name)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(1)}, time.Duration(i)*40*time.Millisecond)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			fill := row.AnimateTo("fill", float32(k.Score), ui.Smooth) * g
			row.Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ink))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(34)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(k.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(t.Space(34)), s.NoShrink(true), s.SingleLine(true))
				// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				track := ui.Box().Style(s.Grow(1), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
				track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					if fill > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*fill), H: r.H}, ink, 999)
					}
					x := r.X + r.W*float32(k.Pass)
					p.Fill(ui.Rect{X: x - 1, Y: r.Y, W: 2, H: r.H}, s.Palette.Text, 0)
				}))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.2f", k.Score)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(t.Space(10)), s.NoShrink(true))
			})
		}
	})
}
