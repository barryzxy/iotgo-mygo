package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CornerSpot is the parent corner a Corner sits in.
type CornerSpot int

// Corner spots.
const (
	CornerTopLeft CornerSpot = iota
	CornerTopRight
	CornerBottomLeft
	CornerBottomRight
)

// Corner places content at a parent's corner; content pops in.
func Corner(spot CornerSpot, content func()) ui.Element {
	c := ui.Current()
	in := ui.Untrack(c.Theme).Space(2)
	b := ui.Box().Style(s.Position(s.Absolute))
	switch spot {
	case CornerTopLeft:
		b.Style(s.Top(in)).Style(s.Left(in))
	case CornerTopRight:
		b.Style(s.Top(in)).Style(s.Right(in))
	case CornerBottomLeft:
		b.Style(s.Bottom(in)).Style(s.Left(in))
	case CornerBottomRight:
		b.Style(s.Bottom(in)).Style(s.Right(in))
	default:
		panic("layout: Corner spot out of range")
	}
	return kit.Arrive(b, s.Transform{Scale: 0.9}, 0).Children(content)
}
