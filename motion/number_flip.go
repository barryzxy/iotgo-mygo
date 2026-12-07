package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFlipOptions tune a NumberFlip.
type NumberFlipOptions struct {
	Value string
	Role  theme.Role
	Color s.Color
	Label string
}

// NumberFlip rolls a value to a new one: differing characters slide.
func NumberFlip(o NumberFlipOptions) ui.Element {
	name := o.Label
	if name == "" {
		name = o.Value
	}
	root := ui.Row().Style(s.MinWidth(0)).Role(ui.RoleText).Label(name)
	anim := theme.Anim(theme.MotionRoll)
	return root.Children(func() {
		txt := theme.Style(o.Role).Apply(ui.Text(o.Value))
		style := s.Of(s.FontFeatures("tnum"), s.SingleLine(true))
		if o.Color.A != 0 {
			style = s.Of(style, s.TextColor(o.Color))
		}
		txt.Style(style).ContentTransition(ui.ContentTransition{Numeric: true, Animation: anim})
	})
}
