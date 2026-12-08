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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Overflow(s.Clip))
	st := ui.NewScrollState()
	// The shadow below reads the scroll state, which is reactive: as the user
	// scrolls the attribute is worked out again without a repaint loop.
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.Background(s.Palette.Background),
			s.Shadow(func() s.BoxShadow {
				if st.Y() > 0 {
					return s.BoxShadow{X: 0, Y: 1, Blur: 4, Spread: 0, Color: kit.Shade(0.1)}
				}
				return s.BoxShadow{}
			}),
		).Children(header)
		ui.ScrollView().Style(s.Grow(1), s.Basis(0)).TrackScroll(st).Children(content)
	})
}
