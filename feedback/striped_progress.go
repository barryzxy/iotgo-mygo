package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StripedProgress is a bar whose fill carries moving stripes.
func StripedProgress(label string, value func() float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: StripedProgress needs a label")
	}
	fraction("StripedProgress", value())
	t := ui.Untrack(c.Theme)
	h := t.Space(2.5)
	root := ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Radius(h/2), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, value())
	return root.Children(func() {
		fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(h/2), s.Background(s.Palette.Accent), s.Overflow(s.Clip))
		width := ui.AnimateTo(func() float32 { return fraction("StripedProgress", value()) }, ui.Smooth)
		fill.Style(s.Width(func() s.Length { return s.Percent(width.Get() * 100) })).Children(func() {
			period := h * 2 * 1.4142
			band := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(-period), s.Right(0), ui.GradientFill(ui.Stripes{Color: s.Palette.AccentText.Alpha(0.22), Width: h, Gap: h, Angle: 45}))
			run := ui.Loop(700*time.Millisecond, ui.Linear)
			band.Style(s.X(func() float32 { return run.Get() * period }))
		})
	})
}
