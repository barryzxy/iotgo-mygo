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
	t := ui.Untrack(c.Theme)
	slot, gap, pad := t.Space(10), t.Space(1), t.Space(2)
	// The active index comes in as a plain pointer, which nothing can follow,
	// so the rail keeps its own signal and hands the change back to the app.
	sel := ui.NewSignal(*active)
	ui.Watch(sel.Get, func(v, _ int) { *active = v })
	root := ui.Column().Style(s.Width(slot+2*pad), s.Gap(gap), s.Padding(pad), s.Align(s.Center))
	return root.Children(func() {
		mark := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Width(3), s.Height(slot), s.Radius(999), s.Background(s.Palette.Accent))
		// The slide is bound to the tween: an index read straight off the
		// pointer is answered once, and the indicator would sit at the first
		// slot for the life of the rail.
		mark.Style(s.Top(ui.AnimateTo(func() float32 { return pad + float32(sel.Get())*(slot+gap) }, ui.Snappy).Get))
		for i, it := range items {
			idx, item := i, it
			b := ui.ButtonBase().Key(i).Style(s.Width(slot), s.Height(slot), s.Radius(t.Radius)).Label(item.Label)
			b.Style(
				s.Background(func() s.Color {
					if idx == sel.Get() {
						return s.Palette.Accent.Alpha(0.12)
					}
					return s.Palette.Accent.Alpha(0)
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.TextColor(func() s.Color {
					if idx == sel.Get() {
						return s.Palette.Accent
					}
					return s.Palette.TextMuted
				}),
			)
			kit.Press(b).Children(func() { ui.Icon(icon.Must(item.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			kit.Click(b, sound.Tap, func() {
				if idx != sel.Peek() {
					sel.Set(idx)
					// SetChanged is the app's notice, not a way of asking for a
					// frame: what follows the signal is redrawn on its own.
					root.SetChanged()
					kit.Log("Rail", "selected", "index", idx)
				}
			})
		}
	})
}
