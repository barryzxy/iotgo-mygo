package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContainerOptions tune a Container.
type ContainerOptions struct {
	// MaxWidth is 64 rem when zero.
	MaxWidth float32
}

// Container is a centered, padded page column; its width animates.
func Container(o ContainerOptions, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	if o.MaxWidth == 0 {
		o.MaxWidth = t.Rem(64)
	}
	if !finite(o.MaxWidth) || o.MaxWidth < 0 {
		panic("layout: Container MaxWidth must be finite and non-negative")
	}
	// TODO(mygo 1.0): .MaxWidth(o.MaxWidth) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(o.MaxWidth), s.Margin(0, s.AutoMargin), s.Padding(theme.InsetSection.Pad()), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}
