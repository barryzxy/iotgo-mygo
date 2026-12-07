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
	t := c.Theme()
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	clicked := ui.Local(root, "clicked", func() bool { return false })
	// TODO(mygo 1.0): this handler changes *clicked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*clicked = true
		sound.Play(sound.Tap)
	})
	if !*clicked {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		phase := root.Loop("pulse", time.Second, ui.Linear)
		pulse := phase * 2
		if pulse > 1 {
			pulse = 2 - pulse
		}
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			grow := 2 + 2*pulse
			p.Border(ui.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow},
				s.Palette.Accent.Alpha(0.2+0.5*pulse), 1, t.Radius+grow)
		})
	}
	return root.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
