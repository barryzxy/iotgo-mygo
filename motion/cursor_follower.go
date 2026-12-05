package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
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
func CursorFollower(c *ui.Context, stage func(), badge func(), o CursorFollowerOptions) ui.Element {
	// A badge is the whole point; a stage with none is a mis-wired card.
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
	root := ui.Box(c).FillWidth().Height(o.Height).Radius(o.Radius).
		Background(t.Surface).Border(1, t.Border).Clip().Center()
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(c, root, used, size)

	// Home the badge to the stage centre until the pointer is truly inside.
	px, py, over := root.PointerPosition()
	tx, ty := used[0]/2, used[1]/2
	if over {
		tx, ty = px+o.OffsetX, py+o.OffsetY
	}
	vis := unit(root.Hovered())
	if !still(c) {
		sp := ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 300),
			Damping:   orFloat(o.Damping, 26),
			Mass:      orFloat(o.Mass, 0.45),
		}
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
		ui.Box(c).Key("cursor-badge").Absolute().Left(tx).Top(ty).
			Opacity(vis).Scale(scale, scale).PassThrough().Children(badge)
	})
}
