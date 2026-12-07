package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DotBadgeOptions tune a DotBadge.
type DotBadgeOptions struct {
	// Color is the dot color; zero is Accent.
	Color s.Color
}

// DotBadge pops a dot over a child's corner.
func DotBadge(o DotBadgeOptions, content func()) ui.Element {
	c := ui.Current()
	if o.Color.A == 0 {
		o.Color = s.Palette.Accent
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		content()
		// TODO(mygo 1.0): .Top(-t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Right(-t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(o.Color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		dot := ui.Box().Style(s.Position(s.Absolute), s.Top(-t.Space(0.75)), s.Right(-t.Space(0.75)), s.Radius(999), s.Background(o.Color), s.BorderWidth(1), s.BorderColor(s.Palette.
			Background)).Style(s.Width(t.Space(2)), s.Height(t.Space(2)))

		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(dot, s.Transform{Scale: 0.5}, 0)
	})
}
