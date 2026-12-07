package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TiltCardOptions tune the 3D tilt arc, depth, hover pop and spring return.
type TiltCardOptions struct {
	// RotationFactor is the peak tilt in degrees; zero uses 16.
	RotationFactor float32
	// Perspective is the camera depth; zero uses a theme-relative default.
	Perspective float32
	// HoverScale is the pop applied while hovered; zero means no scaling.
	HoverScale float32
	// IsReverse flips the tilt to lean away from the pointer.
	IsReverse bool
	// Stiffness, Damping, Mass tune the return spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// TiltCard tilts toward the pointer, then springs flat. A hover pop and the
// tilt arc are tunable, and a reduce-motion host keeps the card flat.
func TiltCard(content func(), o TiltCardOptions) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: TiltCard needs content")
	}
	t := c.Theme()
	if o.RotationFactor <= 0 {
		o.RotationFactor = 16
	}
	if o.Perspective <= 0 {
		o.Perspective = t.Space(200)
	}
	if o.HoverScale <= 0 {
		o.HoverScale = 1
	}
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Padding(t.Space(4)))
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(root, used, size)

	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	x, y, over := root.PointerPosition()
	var rx, ry, sc float32 = 0, 0, 1
	if over && !still() && used[0] > 0 && used[1] > 0 {
		dir := float32(1)
		if o.IsReverse {
			dir = -1
		}
		ry = (x/used[0] - 0.5) * o.RotationFactor * dir
		rx = -(y/used[1] - 0.5) * o.RotationFactor * dir
		sc = o.HoverScale
	}
	arx, ary, asc := rx, ry, sc
	if !still() {
		sp := ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 240),
			Damping:   orFloat(o.Damping, 22),
			Mass:      orFloat(o.Mass, 0.7),
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
		arx = root.Spring("crychic.tilt.rx", rx, sp)
		ary = root.Spring("crychic.tilt.ry", ry, sp)
		asc = root.Spring("crychic.tilt.sc", sc, sp)
	}
	// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.Perspective)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.RotateY), with s.Perspective
	// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.RotateX), with s.Perspective
	return root.RotateX(arx).RotateY(ary).Style(s.ScaleX(asc), s.ScaleY(asc)).Perspective(o.Perspective).Children(content)
}
