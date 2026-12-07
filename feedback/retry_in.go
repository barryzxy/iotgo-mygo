package feedback

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetryInOptions tune a RetryIn.
type RetryInOptions struct {
	// Wait writes seconds left; "Retry in %d s".
	Wait string
	// Retry labels the enabled button; "Retry" when empty.
	Retry string
}

// RetryIn counts down whole seconds, then enables Retry.
func RetryIn(at time.Time, o RetryInOptions) ui.Element {
	c := ui.Current()
	if o.Wait == "" {
		o.Wait = "Retry in %d s"
	}
	if o.Retry == "" {
		o.Retry = "Retry"
	}
	left := at.Sub(c.Now())
	text, waiting := o.Retry, left > 0
	if waiting {
		secs := left / time.Second
		if left%time.Second != 0 {
			secs++
		}
		text = fmt.Sprintf(o.Wait, secs)
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(left - (secs-1)*time.Second)
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Label(text).Disabled(waiting).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	bg := s.Palette.Surface
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get))
	kit.Press(b).Children(func() { kit.Numeric(text).ContentTransition(ui.ContentTransition{Numeric: true, Down: true}) })
	kit.Click(b, sound.Tap, func() {
		kit.Log("RetryIn", "retry")
	})
	return b
}
