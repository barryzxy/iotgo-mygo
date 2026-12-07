package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HolyGrailSlots fill a HolyGrail; only Main is required.
type HolyGrailSlots struct {
	Header, Nav, Main, Aside, Footer func()
}

// HolyGrail lays out header, nav, main, aside and footer.
func HolyGrail(s HolyGrailSlots) ui.Element {
	c := ui.Current()
	if s.Main == nil {
		panic("layout: HolyGrail needs Main")
	}
	t := c.Theme()
	slot := func(key string, fn func()) ui.Element {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		e := ui.Column().Key(key).Style(style.Gap(t.Space(2)), style.Padding(theme.InsetCard.Pad()))
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		return e.Transition(ui.ElementTransition{Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}).
			Children(fn)
	}
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		if s.Header != nil {
			slot("header", s.Header).Background(style.Palette.Surface)
		}
		ui.Row().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
			if s.Nav != nil {
				slot("nav", s.Nav).Width(t.Rem(12))
			}
			slot("main", s.Main).Grow(1).Basis(0)
			if s.Aside != nil {
				slot("aside", s.Aside).Width(t.Rem(12))
			}
		})
		if s.Footer != nil {
			slot("footer", s.Footer).Background(style.Palette.Surface)
		}
	})
}
