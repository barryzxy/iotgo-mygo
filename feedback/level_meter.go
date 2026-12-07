package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fall = ui.Animation{Duration: 700 * time.Millisecond, Ease: ui.EaseIn}

// LevelMeter is audio-style level bars whose peak falls back.
func LevelMeter(label string, level float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: LevelMeter needs a label")
	}
	v := fraction("LevelMeter", level)
	t := c.Theme()
	const n = 12
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.Height(t.Space(5)), s.Align(s.End), s.AlignSelf(s.Start)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, level)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shown := root.AnimateTo("level", v, ui.Animation{Duration: 60 * time.Millisecond})
	held := root.AnimateTo("peak", v, fall)
	if v >= held {
		// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
		held = root.Jump("peak", v)
	}
	return root.Children(func() {
		for i := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			at := float32(i+1) / n
			tint := s.Palette.Success
			switch {
			case at > 0.9:
				tint = s.Palette.Danger
			case at > 0.7:
				tint = s.Palette.Warning
			}
			lit := shown >= at || held >= at && held < at+1.0/n
			// TODO(mygo 1.0): .Width(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(t.Space(1) + t.Space(4)*at) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1)+t.Space(4)*at), s.Radius(t.Space(0.25)))
			if lit {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				bar.Style(s.Background(tint))
			} else {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				bar.Style(s.Background(tint.Alpha(0.15)))
			}
		}
	})
}
