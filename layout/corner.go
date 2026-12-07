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
	in := c.Theme().Space(2)
	b := ui.Box().Style(s.Position(s.Absolute))
	switch spot {
	case CornerTopLeft:
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Top(in)).Style(s.Left(in))
	case CornerTopRight:
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Top(in)).Style(s.Right(in))
	case CornerBottomLeft:
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Bottom(in)).Style(s.Left(in))
	case CornerBottomRight:
		// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Bottom(in)).Style(s.Right(in))
	default:
		panic("layout: Corner spot out of range")
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(b, s.Transform{Scale: 0.9}, 0).Children(content)
}
