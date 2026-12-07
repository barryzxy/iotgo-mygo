package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickyHeader tops a scroll; its shadow fades in once scrolled.
func StickyHeader(header, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Column().Style(s.Overflow(s.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	kit.Settle(root, []float32{st.Y}, func() []float32 { return []float32{st.Y} })
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		head := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.Background(s.Palette.
			Background))
		target := float32(0)
		if st.Y > 0 {
			target = 1
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		a := head.AnimateTo("shadow", target, ui.Snappy)
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		head.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 4, Spread: 0, Color: kit.Shade(0.1 * a)})).Children(header)
		ui.ScrollView().Style(s.Grow(1), s.Basis(0)).TrackScroll(st).Children(content)
	})
}
