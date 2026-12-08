package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PulseButton pulses a ring until clicked.
func PulseButton(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	clicked := ui.NewSignal(false)
	phase := ui.Loop(time.Second, ui.Linear)

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.OnClick(func() {
		clicked.Set(true)
		phase.Stop()
		sound.Play(sound.Tap)
	})
	ui.Show(func() bool { return !clicked.Get() }, func() {
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			pulse := phase.Peek() * 2
			if pulse > 1 {
				pulse = 2 - pulse
			}
			grow := 2 + 2*pulse
			p.Border(ui.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow},
				s.Palette.Accent.Alpha(0.2+0.5*pulse), 1, t.Radius+grow)
		})
	})
	// The ring is painted again as the loop turns: a Draw reads what it is
	// handed and follows nothing of itself, which is what this Effect is for.
	ui.Effect(func() {
		if clicked.Get() {
			return
		}
		phase.Get()
		root.Repaint()
	})
	return root.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
