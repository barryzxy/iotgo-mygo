package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Side is the edge content slides in from.
type Side int

// Sides; Start and End follow the text direction.
const (
	Bottom Side = iota
	Top
	Start
	End
)

// SlideInOptions tune a SlideIn.
type SlideInOptions struct {
	// From is the edge content comes from; Bottom when zero.
	From Side
}

// SlideIn slides content in from an edge on first build.
func SlideIn(o SlideInOptions, content func()) ui.Element {
	return slideFrom(func() Side { return o.From }, content)
}

func slideFrom(from func() Side, content func()) ui.Element {
	if content == nil {
		panic("motion: SlideIn needs content")
	}
	shell := ui.Box()
	return shell.Children(func() {
		kit.Slide(func() int { return int(from()) }, func() {
			switch from() {
			case Bottom, Top, Start, End:
			default:
				panic("motion: SlideIn has an unknown side")
			}
			c := ui.Current()
			d := ui.Untrack(c.Theme).Space(10)
			k := enterOnce()
			offset := func() (float32, float32) {
				var ox, oy float32
				switch from() {
				case Bottom:
					oy = d
				case Top:
					oy = -d
				case Start:
					ox = -d
				case End:
					ox = d
				}
				if c.Direction() == ui.RightToLeft {
					ox = -ox
				}
				return ox * (1 - k.Get()), oy * (1 - k.Get())
			}
			ui.Box().Style(
				s.X(func() float32 { x, _ := offset(); return x }),
				s.Y(func() float32 { _, y := offset(); return y }),
				ui.LiveOpacity(k.Get),
			).Children(content)
		})
	})
}
