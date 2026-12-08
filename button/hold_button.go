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
	t := ui.Untrack(c.Theme)
	pressed := ui.NewSignal(false)
	started := ui.NewSignal(time.Time{})
	fired := ui.NewSignal(false)

	fill := ui.AnimateTo(func() float32 {
		if !pressed.Get() {
			return 0
		}
		elapsed := c.Now().Sub(started.Get())
		if elapsed >= o.Duration {
			return 1
		}
		return float32(elapsed) / float32(o.Duration)
	}, ui.Animation{Duration: o.Duration, Ease: ui.Linear})

	// The hold is timed by a Watch: firing writes a signal, which belongs to
	// an apply rather than to an Effect, and the moment it is due says whether
	// to wait for a frame or hand it to a timer.
	ui.Watch(func() time.Time {
		if !pressed.Get() || fired.Get() {
			return time.Time{}
		}
		return started.Get().Add(o.Duration)
	}, func(due, _ time.Time) {
		if due.IsZero() {
			return
		}
		fire := func() {
			if !pressed.Peek() || fired.Peek() {
				return
			}
			fired.Set(true)
			sound.Play(sound.Success)
			kit.Log("HoldButton", "completed")
		}
		wait := due.Sub(c.Now())
		if wait <= 0 {
			fire()
			return
		}
		cancel := c.After(wait, fire)
		ui.OnCleanup(cancel)
	})

	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed.Set(true)
			started.Set(c.Now())
			fired.Set(false)
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})
	b.Draw(kit.Inside(t.Radius, func(painter *ui.Painter, r ui.Rect) {
		p := fill.Get()
		if p > 0 {
			painter.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * p, H: r.H}, s.Palette.Accent.Alpha(0.25), 0)
		}
	}))
	return b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
