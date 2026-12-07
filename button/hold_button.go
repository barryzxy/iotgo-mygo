package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoldButtonOptions tune a HoldButton.
type HoldButtonOptions struct {
	// Duration is the required hold time.
	Duration time.Duration
}

// HoldButton fills while held and fires when full.
func HoldButton(label string, o HoldButtonOptions) ui.Element {
	c := ui.Current()
	if o.Duration < 0 {
		panic("button: HoldButton duration must be positive")
	}
	if o.Duration == 0 {
		o.Duration = time.Second
	}
	t := c.Theme()
	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	fired := ui.Local(b, "fired", func() bool { return false })
	wasPressed := ui.Local(b, "wasPressed", func() bool { return false })
	started := ui.Local(b, "started", func() time.Time { return time.Time{} })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	pressed := b.Pressed()
	if pressed && !*wasPressed {
		*started = c.Now()
		*fired = false
	}
	*wasPressed = pressed
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	p := b.AnimateTo("hold", unit(pressed), ui.Animation{Duration: o.Duration, Ease: ui.Linear})
	if pressed && !*fired {
		elapsed := c.Now().Sub(*started)
		if elapsed >= o.Duration {
			*fired = true
			sound.Play(sound.Success)
			b.SetChanged()
			kit.Log("HoldButton", "completed")
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(o.Duration - elapsed)
		}
	}
	b.Draw(kit.Inside(t.Radius, func(painter *ui.Painter, r ui.Rect) {
		if p > 0 {
			painter.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * p, H: r.H}, s.Palette.Accent.Alpha(0.25), 0)
		}
	}))
	return b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
