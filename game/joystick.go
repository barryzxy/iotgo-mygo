package game

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JoystickOptions word the stick.
type JoystickOptions struct{ Label string }

// Joystick drags a thumb in a circle; release springs home.
func Joystick(x, y *float32, o JoystickOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Joystick")
	// Written as in-range tests so NaN fails them.
	if x == nil || y == nil || !(*x >= -1 && *x <= 1 && *y >= -1 && *y <= 1) {
		panic(fmt.Sprintf("game: Joystick %q needs x and y in -1..1", o.Label))
	}
	t := c.Theme()
	size, thumb := t.Space(36), t.Space(14)
	reach := (size - thumb) / 2
	root := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	off := ui.NewSignal([2]float32{*x * reach, *y * reach})
	root.Children(func() {
		k := ui.ButtonBase().Label(o.Label).Style(s.Position(s.Absolute), s.Radius(999), s.Cursor(s.CursorGrab)).Style(s.Width(thumb), s.Height(thumb))
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		dx, dy, held := k.Dragged()
		if held && (dx != 0 || dy != 0) {
			nx, ny := off[0]+dx, off[1]+dy
			if d := float32(math.Hypot(float64(nx), float64(ny))); d > reach {
				nx, ny = nx*reach/d, ny*reach/d
			}
			*off = [2]float32{nx, ny}
			*x, *y = nx/reach, ny/reach
			root.SetChanged()
		}
		moved := off[0] != 0 || off[1] != 0
		if !held && moved {
			*off = [2]float32{}
			*x, *y = 0, 0
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Joystick", "released")
		}
		spring := ui.Bouncy
		if held {
			spring = ui.Snappy
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		px := k.AnimateTo("x", off[0], spring)
		py := k.AnimateTo("y", off[1], spring)
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		k.Style(s.Left(reach + px)).Style(s.Top(reach + py))
		lift := k.AnimateTo("lift", unit(held), ui.Snappy)
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		k.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			return t.Accent.Mix(t.AccentHover, max(lift, unit(k.Hovered())))
		}, ui.Snappy).Get)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1 + 3*lift, Blur: 3 + 6*lift, Spread: 0, Color: s.Palette.Text.Alpha(0.12 + 0.08*lift)}))
		root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			p.FillPath(ring(cx, cy, r.W/2), s.Palette.SurfaceHover)
			p.StrokePath(ring(cx, cy, r.W/2-t.Space(0.5)), t.Space(0.5), s.Palette.Border)
			p.StrokePath(ring(cx, cy, reach*0.5), t.Space(0.25), s.Palette.Border.Alpha(0.6))
			if px != 0 || py != 0 {
				var arm ui.Path
				arm.MoveTo(cx, cy).LineTo(cx+px, cy+py)
				p.StrokePath(&arm, t.Space(1.5), s.Palette.Accent.Alpha(0.3))
			}
		}))
	})
	return root
}
