package motion

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// HoverZoom scales content inside a clip while hovered.
)

func HoverZoom(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: HoverZoom needs content")
	}
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(style.Overflow(style.Clip), style.Radius(c.Theme().Radius))
	s := float32(1)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if root.Hovered() {
		s = 1.06
	}
	return root.Children(func() {
		in := ui.Box()
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		k := in.AnimateTo("zoom", s, ui.Smooth)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		in.Style(style.ScaleX(k), style.ScaleY(k)).Children(content)
	})
}
