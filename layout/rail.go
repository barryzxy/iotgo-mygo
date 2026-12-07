package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RailItem names an icon slot and its label.
type RailItem struct{ Icon, Label string }

// Rail is an icon column; the indicator slides.
func Rail(items []RailItem, active *int) ui.Element {
	c := ui.Current()
	if len(items) == 0 || active == nil || *active < 0 || *active >= len(items) {
		panic("layout: Rail needs items and an active index in range")
	}
	t := c.Theme()
	slot, gap, pad := t.Space(10), t.Space(1), t.Space(2)
	root := ui.Column().Style(s.Width(slot+2*pad), s.Gap(gap), s.Padding(pad), s.Align(s.Center))
	return root.Children(func() {
		mark := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Width(3), s.Height(slot), s.Radius(999), s.Background(s.Palette.Accent))
		mark.Style(s.Top(ui.AnimateTo(func() float32 { return pad + float32(*active)*(slot+gap) }, ui.Snappy).Get))
		for i, it := range items {
			idx, item := i, it
			b := ui.ButtonBase().Key(i).Style(s.Width(slot), s.Height(slot), s.Radius(t.Radius)).Label(item.Label)
			b.Style(
				s.Background(func() s.Color {
					if idx == *active {
						return s.Palette.Accent.Alpha(0.12)
					}
					return s.Palette.Accent.Alpha(0)
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.TextColor(func() s.Color {
					if idx == *active {
						return s.Palette.Accent
					}
					return s.Palette.TextMuted
				}),
			)
			kit.Press(b).Children(func() { ui.Icon(icon.Must(item.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			kit.Click(b, sound.Tap, func() {
				if idx != *active {
					*active = idx
					root.SetChanged()
					kit.Log("Rail", "selected", "index", idx)
				}
			})
		}
	})
}