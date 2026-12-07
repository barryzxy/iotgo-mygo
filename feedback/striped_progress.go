package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StripedProgress is a bar whose fill carries moving stripes.
func StripedProgress(label string, value float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: StripedProgress needs a label")
	}
	v := fraction("StripedProgress", value)
	t := c.Theme()
	h := t.Space(2.5)
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Radius(h/2), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, value)
	return root.Children(func() {
		// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(h/2), s.Background(s.Palette.Accent), s.Overflow(s.Clip))
		// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		fill.Style(s.Width(s.Percent(fill.AnimateTo("w", v*100, ui.Smooth)))).Children(func() {
			period := h * 2 * 1.4142
			// TODO(mygo 1.0): .Left(-period) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): stripes are a gradient in 1.0: ui.GradientFill(ui.Stripes{Color, Width, Gap, Angle})
			band := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(-period), s.Right(0)).Style(ui.GradientFill(ui.Stripes{Color: s.Palette.AccentText.Alpha(0.22), Width: h, Gap: h, Angle: 45}))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			band.Style(s.Translate(band.Loop("run", 700*time.Millisecond, ui.Linear)*period, 0))
		})
	})
}
