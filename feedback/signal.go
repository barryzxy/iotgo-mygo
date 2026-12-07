package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Signal is four rising bars, strength 0 to 4.
func Signal(label string, strength int) ui.Element {
	c := ui.Current()
	if label == "" || strength < 0 || strength > 4 {
		panic("feedback: Signal needs a label and a strength from 0 to 4")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.Height(t.Space(4)), s.Align(s.End), s.AlignSelf(s.Start)).
		Role(ui.RoleMeter).Label(label).Range(0, 4, float64(strength))
	return root.Children(func() {
		for i := range 4 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			a := ui.Snappy
			a.Delay = time.Duration(i) * 50 * time.Millisecond
			// TODO(mygo 1.0): .Width(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Width(t.Space(1)), s.Radius(t.Space(0.25)), s.Background(s.Palette.Text.Alpha(0.15)))
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			bar.Style(s.Height(t.Space(1) * float32(i+1))).Children(func() {
				// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				lit := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.InsetEnd(0), s.Bottom(0), s.Radius(t.Space(0.25)), s.Background(s.Palette.Text))
				// TODO(mygo 1.0): .HeightPercent is an attribute now: put s.HeightPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				lit.Style(s.Height(s.Percent(lit.AnimateTo("lit", 100*unit(i < strength), a) * lit.Keyframes("rise", grow, ui.KeyframeOptions{Delay: a.Delay}))))
			})
		}
	})
}
