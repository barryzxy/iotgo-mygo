package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Layers stacks layers on one box; each fades in turn.
func Layers(layers []func()) ui.Element {
	if len(layers) == 0 {
		panic("layout: Layers needs a layer")
	}
	return ui.Box().Children(func() {
		for i, l := range layers {
			b := ui.Box().Key(i)
			if i > 0 {
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Absolute is an attribute now: put s.Absolute(…) in the element's Style, given a signal or a function of the state
				b.Absolute().Top(0).Right(0).Bottom(0).Left(0)
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{}, time.Duration(i)*80*time.Millisecond).Children(l)
		}
	})
}
