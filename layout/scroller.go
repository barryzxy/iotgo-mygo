package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Scroller scrolls sideways; arrows move it a page.
func Scroller(content func()) (root, back, forward ui.Element) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	kit.Settle(root, []float32{st.X, st.MaxX}, func() []float32 { return []float32{st.X, st.MaxX} })
	root.Children(func() {
		arrow := func(glyph, label string, off bool) ui.Element {
			b := ui.Button("").Label(label).Disabled(off).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			})
			return kit.Press(b)
		}
		back = arrow("chevron-left", "Scroll back", st.X <= 0)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.Basis(0)).TrackScroll(st)
		view.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(3))).Children(content)
		})
		forward = arrow("chevron-right", "Scroll forward", st.X >= st.MaxX)
		page := view.LayoutBounds().W
		kit.Click(back, sound.Tap, func() {
			st.ScrollTo(max(0, st.X-page), 0, ui.Smooth)
			kit.Log("Scroller", "back", "x", st.X)
		})
		kit.Click(forward, sound.Tap, func() {
			st.ScrollTo(min(st.MaxX, st.X+page), 0, ui.Smooth)
			kit.Log("Scroller", "forward", "x", st.X)
		})
	})
	return root, back, forward
}
