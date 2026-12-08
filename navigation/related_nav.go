package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RelatedNav is a titled list of links after content. Each row nudges its arrow
// on hover: a wireHover signal feeds a spring, read through an s.X binding, so it
// stays reactive after the one-pass view (no b.Hovered()/AnimateTo poll).
func RelatedNav(title string, links []string, picked *int) ui.Element {
	c := ui.Current()
	if title == "" || len(links) == 0 || picked == nil || *picked < -1 || *picked >= len(links) {
		panic(fmt.Sprintf("navigation: RelatedNav %q needs links and a pick or -1", title))
	}
	t := ui.Untrack(c.Theme)
	nudge := t.Space(1)
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		nudge = -nudge
	}
	root := ui.Column().Style(s.Width(t.Space(80)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(title)
	return root.Children(func() {
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1), t.Space(3)))
		for i, l := range links {
			b := rowBase(l).Key(i)
			hot := wireHover(b)
			k := ui.Spring(func() float32 { return unit(hot.Get()) }, ui.SpringOptions{Duration: 200 * time.Millisecond})
			b.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Text(l).Style(s.Grow(1), s.SingleLine(true), s.TextColor(s.Palette.Accent))
					ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent)).
						Style(s.X(func() float32 { return k.Get() * nudge }))
				})
			})
			kit.Click(b, sound.Tap, func() {
				*picked = i
				root.SetChanged()
				kit.Log("RelatedNav", "picked", "index", i)
			})
		}
	})
}
