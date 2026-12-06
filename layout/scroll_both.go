package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// ScrollBothOptions tune a ScrollBoth.
type ScrollBothOptions struct {
	// Gap spaces content out along both axes.
	Gap float32
	// KeepBars leaves both scroll bars on screen.
	KeepBars bool
	// State keeps the offsets outside the frame, e.g. across routes.
	State *ui.ScrollState
}

// ScrollBoth scrolls content sideways and down, as a canvas or a wide table does.
//
// Usage:
//
//	var st ui.ScrollState // held by the host, so both offsets survive a route swap
//	layout.ScrollBoth(c, layout.ScrollBothOptions{State: &st}, func() {
//		canvas(c)
//	}).FillWidth().Grow(1).MinHeight(0)
//
// As with ScrollArea, the chained Grow(1).MinHeight(0) gives the box a bounded
// height; without one the content is laid out at full size and nothing scrolls.
func ScrollBoth(c *ui.Context, o ScrollBothOptions, content func()) ui.Element {
	t := c.Theme()
	root := ui.Box(c).Clip()
	st := o.State
	if st == nil {
		st = ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	}
	// Settle watches both axes; hosts may request the end with math.MaxFloat32.
	used := func() []float32 {
		return []float32{clampTo(st.X, st.MaxX), st.MaxX, clampTo(st.Y, st.MaxY), st.MaxY}
	}
	kit.Settle(c, root, used(), used)
	root.Children(func() {
		view := ui.ScrollBoth(c).Fill().TrackScroll(st)
		if o.Gap != 0 {
			view = view.Gap(o.Gap)
		}
		if o.KeepBars {
			view = view.KeepScrollbars(true)
		}
		view.Children(content)
		edge := t.Space(3)
		left := ui.Box(c.Key("left")).PassThrough().Absolute().Top(0).Bottom(0).Width(edge).Left(0)
		right := ui.Box(c.Key("right")).PassThrough().Absolute().Top(0).Bottom(0).Width(edge).Right(0)
		fade(left, st.X > 0, 90)
		fade(right, st.X < st.MaxX, 270)
		top := ui.Box(c.Key("top")).PassThrough().Absolute().Left(0).Right(0).Height(edge).Top(0)
		bottom := ui.Box(c.Key("bottom")).PassThrough().Absolute().Left(0).Right(0).Height(edge).Bottom(0)
		fade(top, st.Y > 0, 180)
		fade(bottom, st.Y < st.MaxY, 0)
	})
	return root
}
