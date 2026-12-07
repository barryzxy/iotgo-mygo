package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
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
func ScrollArea(o ScrollAreaOptions, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Box().Style(s.Overflow(s.Clip))
	st := o.State
	if st == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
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
	kit.Settle(root, used(), used)
	root.Children(func() {
		view := ui.ScrollView()
		if o.Horizontal {
			view = ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
			view.HandleInput(wheelSideways(st))
		}
		// TODO(mygo 1.0): .Fill is an attribute now: put s.Fill(…) in the element's Style, given a signal or a function of the state
		view = view.Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(st)
		if o.BarTop != 0 || o.BarBottom != 0 {
			view = view.ScrollbarInsets(o.BarTop, 0, o.BarBottom, 0)
		}
		if o.Gap != 0 {
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			view = view.Style(s.Gap(o.Gap))
		}
		if o.KeepBars {
			view = view.KeepScrollbars(true)
		}
		view.Children(content)
		edge := t.Space(3)
		if o.Horizontal {
			// TODO(mygo 1.0): .Width(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			left := ui.Box().Key("left").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Left(0))
			// TODO(mygo 1.0): .Width(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			right := ui.Box().Key("right").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Right(0))
			fade(left, st.X > 0, 90)
			fade(right, st.X < st.MaxX, 270)
		} else {
			// TODO(mygo 1.0): .Height(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			top := ui.Box().Key("top").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Top(0))
			// TODO(mygo 1.0): .Height(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bottom := ui.Box().Key("bottom").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Bottom(0))
			fade(top, st.Y > 0, 180)
			fade(bottom, st.Y < st.MaxY, 0)
		}
	})
	return root
}

// clampTo keeps a requested offset inside the extent laid out last frame.
func clampTo(v, limit float32) float32 { return min(max(v, 0), limit) }

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// wheelSideways sends a wheel notch sideways.
func wheelSideways(st *ui.ScrollState) func(ui.InputEvent) bool {
	return func(ev ui.InputEvent) bool {
		// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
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
	e.Gradient(kit.Shade(0.12), kit.Shade(0), angle).Style(ui.LiveOpacity(e.AnimateTo("o", target, ui.Snappy)))
}
