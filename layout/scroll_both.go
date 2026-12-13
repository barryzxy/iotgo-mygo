package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollBothOptions tune a ScrollBoth.
type ScrollBothOptions struct {
	// Gap spaces content out along both axes.
	Gap float32
	// KeepBars leaves both scroll bars on screen.
	KeepBars bool
	// State keeps the offsets outside the frame, e.g. across routes. Build it with
	// ui.NewScrollState: the zero value holds nil signals and panics when bound.
	State *ui.ScrollState
}

// ScrollBoth scrolls content sideways and down, as a canvas or a wide table does.
//
// Usage:
//
//	st := ui.NewScrollState() // held by the host, so both offsets survive a route swap
//	layout.ScrollBoth(layout.ScrollBothOptions{State: st}, func() {
//		canvas()
//	}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
//
// As with ScrollArea, the grown box needs a bounded height: without s.Grow(1) and
// s.MinHeight(0) the content is laid out at full size and nothing scrolls.
func ScrollBoth(o ScrollBothOptions, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Position(s.Relative), s.Overflow(s.Clip))
	st := o.State
	if st == nil {
		st = ui.NewScrollState()
	}
	// As with ScrollArea, the scroll state is followed rather than polled, so
	// nothing here has to be settled into a repaint.
	root.Children(func() {
		view := ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(st)
		if o.Gap != 0 {
			view = view.Style(s.Gap(o.Gap))
		}
		if o.KeepBars {
			view = view.KeepScrollbars(true)
		}
		view.Children(content)
		edge := t.Space(3)
		left := ui.Box().Key("left").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Left(0))
		right := ui.Box().Key("right").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Right(0))
		fade(left, func() bool { return st.X() > 0 }, 90)
		fade(right, func() bool { return st.X() < st.MaxX() }, 270)
		top := ui.Box().Key("top").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Top(0))
		bottom := ui.Box().Key("bottom").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Bottom(0))
		fade(top, func() bool { return st.Y() > 0 }, 180)
		fade(bottom, func() bool { return st.Y() < st.MaxY() }, 0)
	})
	return root
}
