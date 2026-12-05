package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// ScrollAreaOptions configures a ScrollArea.
type ScrollAreaOptions struct {
	// Horizontal scrolls sideways; the wheel moves it too.
	Horizontal bool
	// Gap spaces content out along the axis that scrolls.
	Gap float32
	// KeepBars leaves the scrollbar on screen.
	KeepBars bool
	// State keeps the offset outside the frame, e.g. across routes.
	State *ui.ScrollState
	// BarTop and BarBottom shorten the scroll bars, clear of overlays such as
	// a header or a floating composer.
	BarTop, BarBottom float32
}

// ScrollArea scrolls content; edge shadows fade with the offset.
//
// Usage:
//
//	var st ui.ScrollState // held by the host, so the offset survives a route swap
//	layout.ScrollArea(c, layout.ScrollAreaOptions{State: &st}, func() {
//		for _, row := range a.rows {
//			ui.Text(c, row.Name)
//		}
//	}).FillWidth().Grow(1).MinHeight(0)
//
// The chained Grow(1).MinHeight(0) is not decoration. Inside a column that hands
// out no bounded height, the area grows to fit its content and never scrolls.
func ScrollArea(c *ui.Context, o ScrollAreaOptions, content func()) ui.Element {
	t := c.Theme()
	root := ui.Box(c).Clip()
	st := o.State
	if st == nil {
		st = ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	}
	// Settle watches the axis that scrolls. A host may ask for the end with
	// math.MaxFloat32, so compare where the container will land, not the raw
	// request it rewrites every frame.
	used := func() []float32 {
		if o.Horizontal {
			return []float32{clampTo(st.X, st.MaxX), st.MaxX}
		}
		return []float32{clampTo(st.Y, st.MaxY), st.MaxY}
	}
	kit.Settle(c, root, used(), used)
	root.Children(func() {
		view := ui.Scroll(c)
		if o.Horizontal {
			view = ui.ScrollHorizontal(c)
			view.HandleInput(wheelSideways(st))
		}
		view = view.Fill().TrackScroll(st)
		if o.BarTop != 0 || o.BarBottom != 0 {
			view = view.ScrollbarInsets(o.BarTop, 0, o.BarBottom, 0)
		}
		if o.Gap != 0 {
			view = view.Gap(o.Gap)
		}
		if o.KeepBars {
			view = view.KeepScrollbars(true)
		}
		view.Children(content)
		edge := t.Space(3)
		if o.Horizontal {
			left := ui.Box(c.Key("left")).PassThrough().Absolute().Top(0).Bottom(0).Width(edge).Left(0)
			right := ui.Box(c.Key("right")).PassThrough().Absolute().Top(0).Bottom(0).Width(edge).Right(0)
			fade(left, st.X > 0, 90)
			fade(right, st.X < st.MaxX, 270)
		} else {
			top := ui.Box(c.Key("top")).PassThrough().Absolute().Left(0).Right(0).Height(edge).Top(0)
			bottom := ui.Box(c.Key("bottom")).PassThrough().Absolute().Left(0).Right(0).Height(edge).Bottom(0)
			fade(top, st.Y > 0, 180)
			fade(bottom, st.Y < st.MaxY, 0)
		}
	})
	return root
}

// clampTo keeps a requested offset inside the extent laid out last frame.
func clampTo(v, limit float32) float32 { return min(max(v, 0), limit) }

// wheelSideways sends a wheel notch sideways.
func wheelSideways(st *ui.ScrollState) func(ui.InputEvent) bool {
	return func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll || ev.DX != 0 || ev.DY == 0 || st.MaxX <= 0 {
			return false
		}
		st.ScrollTo(st.X+ev.DY, 0, ui.Smooth)
		return true
	}
}

// fade shades an edge content still runs past.
func fade(e ui.Element, show bool, angle float32) {
	target := float32(0)
	if show {
		target = 1
	}
	e.Gradient(kit.Shade(0.12), kit.Shade(0), angle).Opacity(e.AnimateTo("o", target, ui.Snappy))
}
