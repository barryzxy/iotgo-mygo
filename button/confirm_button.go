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

	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	armed := ui.Local(b, "armed", func() bool { return false })
	until := ui.Local(b, "until", func() time.Time { return time.Time{} })
	if *armed {
		if !c.Now().Before(*until) {
			*armed = false
			kit.Log("ConfirmButton", "disarmed")
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
			c.After(until.Sub(c.Now()))
		}
	}
	// TODO(mygo 1.0): this handler changes *armed, *until, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		if *armed {
			*armed = false
			sound.Play(sound.Delete)
			b.SetChanged()
			kit.Log("ConfirmButton", "confirmed")
		} else {
			*armed = true
			*until = c.Now().Add(3 * time.Second)
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(3 * time.Second)
			sound.Play(sound.Warning)
			kit.Log("ConfirmButton", "armed")
		}
	})
	bg, fg, text := s.Palette.Surface, s.Palette.Text, label
	if *armed {
		bg, fg, text = s.Palette.Danger, s.Palette.AccentText, o.Prompt
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): .Background(b.AnimateColor("bg", bg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b.Label(text).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get), s.TextColor(fg)).Children(func() {
		ui.Text(text).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
	})
	return b
}
