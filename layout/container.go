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
	// MaxWidthFrom overrides MaxWidth when set.
	MaxWidthFrom func() float32
}

// Container is a centered, padded page column; its width animates.
func Container(o ContainerOptions, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	limit := func() float32 {
		w := o.MaxWidth
		if o.MaxWidthFrom != nil {
			w = o.MaxWidthFrom()
		}
		if w == 0 {
			w = t.Rem(64)
		}
		return w
	}
	if o.MaxWidthFrom == nil {
		w := limit()
		if !finite(w) || w < 0 {
			panic("layout: Container MaxWidth must be finite and non-negative")
		}
	}
	return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(limit), s.Margin(0, s.AutoMargin), s.Padding(theme.InsetSection.Pad()), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}
