package form

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepHeader numbers steps; connectors fill and the current step pops.
func StepHeader(steps []string, current int) ui.Element {
	c := ui.Current()
	if len(steps) == 0 || current < 0 || current >= len(steps) {
		panic(fmt.Sprintf("form: StepHeader step %d of %d", current, len(steps)))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	return root.Children(func() {
		for i, step := range steps {
			if i > 0 {
				line := ui.Box().Style(s.Grow(1), s.Height(t.Space(0.5)), s.Radius(999))
				// The step just reached fills its connector as the header is made,
				// while the ones before it stand full and the ones after it empty:
				// the header is made again on each step, so only that one moves.
				var fill *ui.Animated
				switch {
				case i < current:
					fill = ui.NewAnimated(1, ui.Smooth)
				case i == current:
					fill = ui.NewAnimated(0, ui.Smooth)
					fill.Set(1)
				default:
					fill = ui.NewAnimated(0, ui.Smooth)
				}
				line.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, s.Palette.Border, r.H/2)
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Peek(), H: r.H}, s.Palette.Accent, r.H/2)
				})
				// A Draw runs on repaint, so the line asks for the frames the fill
				// moves in rather than reading its value behind the painter's back.
				ui.Watch(fill.Get, func(_, _ float32) { line.Repaint() })
			}
			reached := i <= current
			dot := ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Radius(999), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			bg, ink := s.Palette.Background, s.Palette.TextMuted
			if reached {
				bg, ink = s.Palette.Accent, s.Palette.AccentText
			}
			dot.Style(s.Background(bg), s.TextColor(ink))
			if i == current && current > 0 {
				// The current dot pops as it arrives: the sequence plays once, as
				// the header is made for the step that just came.
				pop := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 120 * time.Millisecond, Value: 1.2}, {At: 280 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				dot.Style(ui.LivePose(ui.AnimatedPose{Scale: pop}))
			}
			dot.Children(func() {
				if i < current {
					ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				} else {
					ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(600))
				}
			})
			name := ui.Text(step).Style(s.SingleLine(true))
			if !reached {
				name.Style(s.TextColor(s.Palette.TextMuted))
			}
		}
	})
}
