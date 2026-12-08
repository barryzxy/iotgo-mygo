package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShelfOptions tune a Shelf.
type ShelfOptions struct {
	// Action labels the link; "See all" when empty.
	Action string
}

// Shelf is a titled sideways row with a see-all link.
func Shelf(title string, o ShelfOptions, content func()) (root, seeAll ui.Element) {
	c := ui.Current()
	if o.Action == "" {
		o.Action = "See all"
	}
	t := ui.Untrack(c.Theme)
	hot := ui.NewSignal(false)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1))
			seeAll = ui.ButtonBase().Style(s.Gap(t.Space(1)), s.Radius(t.Radius), s.Padding(t.Space(1)),
				s.TextColor(func() s.Color {
					if hot.Get() {
						return s.Palette.AccentHover
					}
					return s.Palette.Accent
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)
			seeAll.OnHover(func(in bool) { hot.Set(in) })
			kit.Press(seeAll).Children(func() {
				ui.Text(o.Action)
				arrow := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				nudge := ui.AnimateTo(func() float32 { return 2 * unit(hot.Get()) }, ui.Snappy)
				arrow.Style(s.X(nudge.Get))
			})
			kit.Click(seeAll, sound.Tap, func() {
				kit.Log("Shelf", "see all")
			})
		})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(t.Space(3))).Children(content)
		})
	})
	_ = c
	return root, seeAll
}
