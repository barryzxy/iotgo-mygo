package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollAreaOptions configures a ScrollArea.
type ScrollAreaOptions struct {
	// Horizontal scrolls sideways; the wheel moves it too.
	Horizontal bool
	// Gap spaces content out along the axis that scrolls.
	Gap float32
	// Pad insets the scrolled content inside the view. Prefer this over
	// Style(Padding) on the returned area: padding the root shrinks the
	// ScrollView and leaves the scrollbar floating inward over the fields.
	Pad s.Edges
	// KeepBars leaves the scrollbar on screen.
	KeepBars bool
	// HideBars drops the scroll bars and, with them, their pointer target: the
	// wheel, a trackpad swipe, ScrollTo and the keyboard still move the content.
	// A bar's track is a dozen DIP thick and floats over the content it scrolls,
	// so a strip shorter than that — a toolbar row — would lose the presses
	// landing on its lower half to a drag it never meant to start.
	HideBars bool
	// State keeps the offset outside the frame, e.g. across routes. Build it with
	// ui.NewScrollState: the zero value holds nil signals and panics when bound.
	State *ui.ScrollState
	// BarTop and BarBottom shorten the scroll bars, clear of overlays such as
	// a header or a floating composer.
	BarTop, BarBottom float32
}

// ScrollArea scrolls content; edge shadows fade with the offset.
//
// Usage:
//
//	st := ui.NewScrollState() // held by the host, so the offset survives a route swap
//	layout.ScrollArea(layout.ScrollAreaOptions{State: st, Pad: s.Pad(8)}, func() {
//		for _, row := range a.rows {
//			ui.Text(row.Name)
//		}
//	}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
//
// The s.Grow(1) and s.MinHeight(0) in that Style are not decoration. Inside a
// column that hands out no bounded height, the area grows to fit its content and
// never scrolls. Do not Style(Padding) on the area itself — use Options.Pad so the
// bar stays flush with the pane edge.
func ScrollArea(o ScrollAreaOptions, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Position(s.Relative), s.Overflow(s.Clip))
	st := o.State
	if st == nil {
		st = ui.NewScrollState()
	}
	// No settling loop is needed here: a scroll state is read reactively, so
	// what follows it is drawn again as the user scrolls, which is what the
	// shadows below do.
	root.Children(func() {
		view := ui.ScrollView()
		if o.Horizontal {
			view = ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
			view.OnScroll(wheelSideways(st))
		}
		view = view.Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(st)
		if o.BarTop != 0 || o.BarBottom != 0 {
			view = view.ScrollbarInsets(s.Pad(o.BarTop, 0, o.BarBottom, 0))
		}
		if o.Gap != 0 {
			view = view.Style(s.Gap(o.Gap))
		}
		if o.KeepBars {
			view = view.KeepScrollbars(true)
		}
		if o.HideBars {
			view = view.Scrollbars(false)
		}
		view.Children(func() {
			if o.Pad.IsSet() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(o.Pad)).Children(content)
				return
			}
			content()
		})
		edge := t.Space(3)
		if o.Horizontal {
			left := ui.Box().Key("left").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Left(0))
			right := ui.Box().Key("right").PassThrough(true).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(edge), s.Right(0))
			fade(left, func() bool { return st.X() > 0 }, 90)
			fade(right, func() bool { return st.X() < st.MaxX() }, 270)
		} else {
			top := ui.Box().Key("top").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Top(0))
			bottom := ui.Box().Key("bottom").PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(edge), s.Bottom(0))
			fade(top, func() bool { return st.Y() > 0 }, 180)
			fade(bottom, func() bool { return st.Y() < st.MaxY() }, 0)
		}
	})
	return root
}

// wheelSideways sends a wheel notch sideways.
func wheelSideways(st *ui.ScrollState) func(ui.ScrollEvent) bool {
	return func(ev ui.ScrollEvent) bool {
		if ev.DX != 0 || ev.DY == 0 || st.MaxX() <= 0 {
			return false
		}
		st.ScrollTo(st.X()+ev.DY, 0, ui.Smooth)
		return true
	}
}

// fade shades an edge content still runs past.
func fade(e ui.Element, show func() bool, angle float32) {
	o := ui.AnimateTo(func() float32 { return unit(show()) }, ui.Snappy)
	e.Style(ui.GradientFill(ui.LinearGradient{Angle: angle, From: kit.Shade(0.12), To: kit.Shade(0)})).
		Style(ui.LiveOpacity(func() float32 { return o.Get() }))
}
