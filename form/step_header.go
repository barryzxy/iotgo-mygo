package form

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepHeader numbers steps; connectors fill and the current step pops.
func StepHeader(steps []string, current int) ui.Element {
	c := ui.Current()
	if len(steps) == 0 || current < 0 || current >= len(steps) {
		panic(fmt.Sprintf("form: StepHeader step %d of %d", current, len(steps)))
	}
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	last := ui.NewSignal[int](current)
	run := ui.NewSignal(0)
	if current != last.Peek() {
		last.Set(current)
		(*run)++
	}
	return root.Children(func() {
		for i, step := range steps {
			if i > 0 {
				line := ui.Box().Style(s.Grow(1), s.Height(t.Space(0.5)), s.Radius(999))
				fill := line.AnimateTo("fill", unit(i <= current), ui.Smooth)
				line.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, s.Palette.Border, r.H/2)
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, s.Palette.Accent, r.H/2)
				})
			}
			reached := i <= current
			dot := ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Radius(999), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			bg, ink := s.Palette.Background, s.Palette.TextMuted
			if reached {
				bg, ink = s.Palette.Accent, s.Palette.AccentText
			}
			dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ink))
			if i == current && *run > 0 {
				k := dot.Keyframes("pop", []ui.Keyframe{{Value: 1}, {At: 120 * time.Millisecond, Value: 1.2},
					{At: 280 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Run: *run})
				dot.Style(s.ScaleX(k), s.ScaleY(k))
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
