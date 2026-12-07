package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentProgress is n segments filling in order.
func SegmentProgress(label string, n, done int) ui.Element {
	c := ui.Current()
	if label == "" || n < 1 || done < 0 || done > n {
		panic("feedback: SegmentProgress needs a label, n >= 1 and 0 <= done <= n")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleProgress).Label(label).Range(0, float64(n), float64(done))
	return root.Children(func() {
		for i := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1.5)), s.Radius(t.Space(0.75)), s.Background(s.Palette.Border), s.Overflow(s.Clip))
			seg.Children(func() {
				a := ui.Smooth
				a.Delay = time.Duration(i) * 60 * time.Millisecond
				fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Background(s.Palette.Accent))
				// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				fill.WidthPercent(fill.AnimateTo("w", 100*unit(i < done), a))
			})
		}
	})
}
