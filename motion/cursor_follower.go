package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CursorFollowerOptions tune a CursorFollower stage.
type CursorFollowerOptions struct {
	// Height is the stage height; t.Space(48) when zero.
	Height float32
	// Radius is the stage corner radius; t.Radius when zero.
	Radius float32
	// OffsetX and OffsetY push the badge clear of the pointer; 12 each when
	// both are left at zero, so a wide badge still reads as the cursor.
	OffsetX float32
	OffsetY float32
	// Stiffness, Damping, Mass tune the follow spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// CursorFollower paints caller stage content in a clipped panel and floats a
// second piece of caller content, the badge, over the pointer while hovered.
// The badge fades in on enter and out on leave, so a card turns the
// cursor into a "View" pill without repainting the stage. The badge passes
// pointer events through so it never steals the hover it tracks. Reduce-motion hosts
// still follow the pointer but skip the trailing spring and the fade.
func CursorFollower(stage func(), badge func(), o CursorFollowerOptions) ui.Element {
	// A badge is the whole point; a stage with none is a mis-wired card.
	c := ui.Current()
	if badge == nil {
		panic("motion: CursorFollower needs a badge")
	}
	t := c.Theme()
	o.Height = positive("CursorFollower", "Height", o.Height, t.Space(48))
	if o.Radius <= 0 {
		o.Radius = t.Radius
	}
	if o.OffsetX == 0 && o.OffsetY == 0 {
		o.OffsetX, o.OffsetY = 12, 12
	}
	// MyGo 的 ui.Theme 只给到 Surface 这一层最淡的中性面，组件层再叠 alpha 就是
	// 别的件的写法（见 data/grouped_list.go），这里跟随同一惯例而不是自造 token。
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(o.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(o.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center))
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(root, used, size)

	// Home the badge to the stage centre until the pointer is truly inside.
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	px, py, over := root.PointerPosition()
	tx, ty := used[0]/2, used[1]/2
	if over {
		tx, ty = px+o.OffsetX, py+o.OffsetY
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	vis := unit(root.Hovered())
	if !still() {
		sp := ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 300),
			Damping:   orFloat(o.Damping, 26),
			Mass:      orFloat(o.Mass, 0.45),
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
		tx = root.Spring("crychic.cursor.x", tx, sp)
		ty = root.Spring("crychic.cursor.y", ty, sp)
		vis = clamp32(root.Spring("crychic.cursor.vis", vis,
			ui.SpringOptions{Duration: 160 * time.Millisecond}), 0, 1)
	}
	return root.Children(func() {
		if stage != nil {
			stage()
		}
		// Skip the subtree once the fade has fully left to save the paint.
		if vis <= 0.02 {
			return
		}
		scale := 0.7 + 0.3*vis
		// TODO(mygo 1.0): .Left(tx) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(ty) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Opacity(vis) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Box().Key("cursor-badge").Style(s.Position(s.Absolute), s.Left(tx), s.Top(ty), s.Opacity(vis)).Style(s.ScaleX(scale), s.ScaleY(scale)).PassThrough(true).Children(badge)
	})
}
