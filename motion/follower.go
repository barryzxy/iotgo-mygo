package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowerOptions tune a Follower.
type FollowerOptions struct {
	// Height is the area's height; t.Space(40) when zero.
	Height float32
}

var lag = ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.3}}

// Follower's dot trails the pointer on a spring.
func Follower(o FollowerOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(positive("Follower", "Height", o.Height, t.Space(40))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(positive("Follower", "Height", o.Height, t.Space(40))), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.Overflow(s.Clip))
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(root, used, size)
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	x, y, over := root.PointerPosition()
	if !over {
		x, y = used[0]/2, used[1]/2
	}
	d := t.Space(4)
	return root.Children(func() {
		dot := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Radius(999), s.Background(s.Palette.Accent)).Style(s.Width(d), s.Height(d))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		dot.Style(s.Translate(dot.AnimateTo("x", x-d/2, lag), dot.AnimateTo("y", y-d/2, lag)))
	})
}
