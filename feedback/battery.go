package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Battery fills to a level; charging pulses a bolt.
func Battery(label string, level float64, charging bool) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: Battery needs a label")
	}
	v := fraction("Battery", level)
	t := c.Theme()
	w, h, line := t.Space(8), t.Space(4), t.Space(0.375)
	tint := s.Palette.Success
	switch {
	case charging:
		tint = s.Palette.Accent
	case v <= 0.2:
		tint = s.Palette.Danger
	}
	root := ui.Row().Style(s.AlignSelf(s.Start)).Role(ui.RoleMeter).Label(label).Range(0, 1, level)
	return root.Children(func() {
		// One cell stacks the bolt over the body.
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
			// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			body := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Space(1)), s.BorderWidth(line), s.BorderColor(s.Palette.TextMuted)).Style(s.Width(w), s.Height(h))
			body.Children(func() {
				// TODO(mygo 1.0): .Top(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Bottom(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Start(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Start(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				fill := ui.Box().Style(s.Position(s.Absolute), s.Top(t.Space(0.5)), s.Bottom(t.Space(0.5)), s.InsetStart(t.Space(0.5)), s.Radius(t.Space(0.5)))
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				level := ui.AnimateTo(func() float32 { return v }, ui.Smooth)
				inner := w - 2*line - t.Space(1)
				fill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tint }, quick).Get)).Style(s.Width(func() float32 { return inner * level.Get() }))
			})
			if charging {
				bolt := ui.Icon(icon.Must("zap")).Style(s.ColumnStart(1), s.RowStart(1), s.JustifySelf(s.Center), s.AlignSelf(s.Center), s.TextColor(s.Palette.
					Text)).Style(s.Width(16), s.Height(16))
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				pulse := ui.Loop(1200*time.Millisecond, ui.Bounce(ui.EaseInOut))
				bolt.Style(ui.LiveOpacity(func() float32 { return 0.4 + 0.6*pulse.Get() }))
			}
		})
		// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(0.75)), s.Height(h/2)).Style(s.Background(s.Palette.TextMuted), s.Radius(0, t.Space(0.5), t.Space(0.5), 0))
	})
}
