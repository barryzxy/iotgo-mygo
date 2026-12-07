package display

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountBadge shows a rolling count over a child's corner.
func CountBadge(count func() int, content func()) ui.Element {
	c := ui.Current()
	if count() < 0 {
		panic("display: CountBadge count must be non-negative")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		content()
		// TODO(mygo 1.0): .Top(-t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Right(-t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetBadge.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		badge := ui.Row().Style(s.Position(s.Absolute), s.Top(-t.Space(1.5)), s.Right(-t.Space(1.5)), s.Padding(theme.InsetBadge.Pad()), s.Radius(999), s.Background(s.Palette.
			Danger), s.TextColor(s.Palette.
			AccentText), s.BorderWidth(1), s.BorderColor(s.Palette.
			Background))
		badge.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(func() string {
				n := count()
				if n > 99 {
					return "99+"
				}
				return strconv.Itoa(n)
			}).Style(s.FontSize(t.Rem(0.75)))
		})
	})
}
