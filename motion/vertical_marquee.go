package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// VerticalMarqueeOptions tune a VerticalMarquee.
)

type VerticalMarqueeOptions struct {
	// Height is the window shown; t.Space(40) when zero.
	Height float32
	// Speed is DIPs per second; t.Space(6) when zero.
	Speed float32
}

// VerticalMarquee loops a column of content; hover pauses it.
func VerticalMarquee(o VerticalMarqueeOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: VerticalMarquee needs content")
	}
	t := c.Theme()
	h := positive("VerticalMarquee", "Height", o.Height, t.Space(40))
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return marquee(true, positive("VerticalMarquee", "Speed", o.Speed, t.Space(6)), content).Style(s.Height(h))
}
