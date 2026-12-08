package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HolyGrailSlots fill a HolyGrail; only Main is required.
type HolyGrailSlots struct {
	Header, Nav, Main, Aside, Footer func()
}

// HolyGrail lays out header, nav, main, aside and footer.
func HolyGrail(slots HolyGrailSlots) ui.Element {
	c := ui.Current()
	if slots.Main == nil {
		panic("layout: HolyGrail needs Main")
	}
	t := ui.Untrack(c.Theme)
	slot := func(key string, fn func()) ui.Element {
		return ui.Column().Key(key).Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), collapseMotion).Children(fn)
	}
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		if slots.Header != nil {
			slot("header", slots.Header).Style(s.Background(s.Palette.Surface))
		}
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			if slots.Nav != nil {
				slot("nav", slots.Nav).Style(s.Width(t.Rem(12)))
			}
			slot("main", slots.Main).Style(s.Grow(1), s.Basis(0))
			if slots.Aside != nil {
				slot("aside", slots.Aside).Style(s.Width(t.Rem(12)))
			}
		})
		if slots.Footer != nil {
			slot("footer", slots.Footer).Style(s.Background(s.Palette.Surface))
		}
	})
}
