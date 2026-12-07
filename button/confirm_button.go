package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmButtonOptions tune a ConfirmButton.
type ConfirmButtonOptions struct {
	// Prompt labels the armed state.
	Prompt string
}

// ConfirmButton arms once, then confirms within three seconds.
func ConfirmButton(label string, o ConfirmButtonOptions) ui.Element {
	c := ui.Current()
	if o.Prompt == "" {
		o.Prompt = "Sure?"
	}

	armed := ui.NewSignal(false)
	deadline := ui.NewSignal(time.Time{})

	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))

	// The arming is timed by a Watch: a write of `armed` belongs to an apply
	// rather than to an Effect, and the deadline is what says whether the
	// prompt is still live.
	ui.Watch(func() time.Time {
		if !armed.Get() {
			return time.Time{}
		}
		return deadline.Get()
	}, func(until, _ time.Time) {
		if until.IsZero() {
			return
		}
		wait := until.Sub(c.Now())
		if wait <= 0 {
			armed.Set(false)
			kit.Log("ConfirmButton", "disarmed")
			return
		}
		cancel := c.After(wait, func() {
			if armed.Peek() {
				armed.Set(false)
				kit.Log("ConfirmButton", "disarmed")
			}
		})
		ui.OnCleanup(cancel)
	})

	b.OnClick(func() {
		if armed.Get() {
			armed.Set(false)
			deadline.Set(time.Time{})
			sound.Play(sound.Delete)
			kit.Log("ConfirmButton", "confirmed")
			return
		}
		armed.Set(true)
		deadline.Set(c.Now().Add(3 * time.Second))
		sound.Play(sound.Warning)
		kit.Log("ConfirmButton", "armed")
	})

	b.Style(s.Dynamic(func() s.Attr {
		bg, fg := s.Palette.Surface, s.Palette.Text
		if armed.Get() {
			bg, fg = s.Palette.Danger, s.Palette.AccentText
		}
		return s.Of(s.Background(bg), s.TextColor(fg))
	})).Label(func() string {
		if armed.Get() {
			return o.Prompt
		}
		return label
	}).Children(func() {
		ui.Text(func() string {
			if armed.Get() {
				return o.Prompt
			}
			return label
		}).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
	})
	return b
}
