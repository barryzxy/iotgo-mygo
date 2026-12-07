package color

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NamedColor is a color and what people call it.
type NamedColor struct {
	Name  string
	Color s.Color
}

// ColorName shows the nearest of names for value; it cross-fades.
func ColorName(value s.Color, names []NamedColor) ui.Element {
	c := ui.Current()
	if len(names) == 0 {
		panic("color: ColorName needs names")
	}
	best, near := "", math.Inf(1)
	l, a, b := oklab(value)
	for i, n := range names {
		if n.Name == "" {
			panic(fmt.Sprintf("color: ColorName entry %d has no name", i))
		}
		nl, na, nb := oklab(n.Color)
		if d := math.Hypot(math.Hypot(l-nl, a-na), b-nb); d < near {
			best, near = n.Name, d
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		swatch(value, t.Space(8), t.Space(8))
		ui.Column().Children(func() {
			ui.Text(best).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
			kit.Muted(hexOf(value)).ContentTransition(ui.ContentTransition{})
		})
	})
}
