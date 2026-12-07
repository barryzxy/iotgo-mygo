package motion

import s "github.com/egoist/mygo/style"

import "github.com/egoist/mygo/ui"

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
	c := ui.Current()
	if content == nil {
		panic("motion: SlideIn needs content")
	}
	d := c.Theme().Space(6)
	var x, y float32
	switch o.From {
	case Bottom:
		y = d
	case Top:
		y = -d
	case Start:
		x = -d
	case End:
		x = d
	default:
		panic("motion: SlideIn has an unknown side")
	}
	if c.Direction() == ui.RightToLeft {
		x = -x
	}
	root := ui.Box()
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := root.Keyframes("crychic.in", arrive)
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Style(s.Translate(x*(1-k), y*(1-k))).Style(ui.LiveOpacity(k)).Children(content)
}
