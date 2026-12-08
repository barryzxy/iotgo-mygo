package color

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorBlindOptions tune a ColorBlind.
type ColorBlindOptions struct {
	// Names title the normal, protan, deutan and tritan rows.
	Names [4]string
}

// ColorBlind shows colors as color-blind eyes see them.
func ColorBlind(colors []s.Color, o ColorBlindOptions) ui.Element {
	c := ui.Current()
	if len(colors) == 0 {
		panic("color: ColorBlind needs colors")
	}
	if o.Names == ([4]string{}) {
		o.Names = [4]string{"Normal", "Protan", "Deutan", "Tritan"}
	}
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5))).Children(func() {
		for k, name := range o.Names {
			row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup).Label(name).Key(k)
			kit.Arrive(row, s.Transform{X: -t.Space(2)}, time.Duration(k)*60*time.Millisecond).Children(func() {
				kit.Muted(name).Style(s.Width(t.Space(18)))
				for i, col := range colors {
					if k > 0 {
						col = seen(col, k-1)
					}
					swatch(col, t.Space(8), t.Space(8)).Key(i)
				}
			})
		}
	})
}
