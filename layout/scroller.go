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
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	st := ui.NewScrollState()
	kit.Settle(root, []float32{st.X(), st.MaxX()}, func() []float32 { return []float32{st.X(), st.MaxX()} })
	root.Children(func() {
		arrow := func(glyph, label string, off func() bool) ui.Element {
			b := ui.Button("").Label(label).Disabled(off).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			})
			return kit.Press(b)
		}
		back = arrow("chevron-left", "Scroll back", func() bool { return st.X() <= 0 })
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.Basis(0)).TrackScroll(st)
		view.Children(func() {
			ui.Row().Style(s.Gap(t.Space(3))).Children(content)
		})
		kit.Settle(view, []float32{st.MaxX()}, func() []float32 { return []float32{st.MaxX()} })
		forward = arrow("chevron-right", "Scroll forward", func() bool { return st.X() >= st.MaxX() })
		kit.Click(back, sound.Tap, func() {
			page := view.LayoutBounds().W
			st.ScrollTo(max(0, st.X()-page), 0, ui.Smooth)
			kit.Log("Scroller", "back", "x", st.X())
		})
		kit.Click(forward, sound.Tap, func() {
			page := view.LayoutBounds().W
			st.ScrollTo(min(st.MaxX(), st.X()+page), 0, ui.Smooth)
			kit.Log("Scroller", "forward", "x", st.X())
		})
	})
	return root, back, forward
}