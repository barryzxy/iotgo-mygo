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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		content()
		badge := ui.Row().Style(s.Position(s.Absolute), s.Top(-t.Space(1.5)), s.Right(-t.Space(1.5)), s.Padding(theme.InsetBadge.Pad()), s.Radius(999), s.Background(s.Palette.
			Danger), s.TextColor(s.Palette.
			AccentText), s.BorderWidth(1), s.BorderColor(s.Palette.
			Background))
		badge.Children(func() {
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
