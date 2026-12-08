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
				b.Style(s.Position(s.Absolute)).Style(s.Top(0)).Style(s.Right(0)).Style(s.Bottom(0)).Style(s.Left(0))
			}
			kit.Arrive(b, s.Transform{}, time.Duration(i)*80*time.Millisecond).Children(l)
		}
	})
}
