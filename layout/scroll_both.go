package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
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
func ScrollBoth(o ScrollBothOptions, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Box().Style(s.Overflow(s.Clip))
	st := o.State
	if st == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
		st = ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	}
	// Settle watches both axes; hosts may request the end with math.MaxFloat32.
	used := func() []float32 {
		return []float32{clampTo(st.X, st.MaxX), st.MaxX, clampTo(st.Y, st.MaxY), st.MaxY}
	}
	kit.Settle(root, used(), used)
	root.Children(func() {
		view := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(st)
		if o.Gap != 0 {
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			view = view.Style(s.Gap(o.Gap))
		}
		if o.KeepBars {
			view = view.KeepScrollbars(true)
		}
		view.Children(content)
		edge := t.Space(3)
		// TODO(mygo 1.0): .Width(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		left := ui.Box().Key("left").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Left(0))
		// TODO(mygo 1.0): .Width(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		right := ui.Box().Key("right").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Right(0))
		fade(left, st.X > 0, 90)
		fade(right, st.X < st.MaxX, 270)
		// TODO(mygo 1.0): .Height(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		top := ui.Box().Key("top").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Top(0))
		// TODO(mygo 1.0): .Height(edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bottom := ui.Box().Key("bottom").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Bottom(0))
		fade(top, st.Y > 0, 180)
		fade(bottom, st.Y < st.MaxY, 0)
	})
	return root
}
