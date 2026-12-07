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
	// TODO(mygo 1.0): .Width(slot + 2*pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(slot+2*pad), s.Gap(gap), s.Padding(pad), s.Align(s.Center))
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(slot) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		mark := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Width(3), s.Height(slot), s.Radius(999), s.Background(s.Palette.Accent))
		// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		mark.Style(s.Top(ui.AnimateTo(func() float32 { return pad + float32(*active)*(slot+gap) }, ui.Snappy).Get))
		for i, it := range items {
			b := ui.ButtonBase().Key(i).Style(s.Width(slot), s.Height(slot)).Style(s.Radius(t.Radius)).Label(it.Label)
			bg, fg := s.Palette.Accent.Alpha(0), s.Palette.TextMuted
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if i == *active {
				bg, fg = s.Palette.Accent.Alpha(0.12), s.Palette.Accent
			} else if b.Hovered() {
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get))
			kit.Press(b).Children(func() { ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			kit.Click(b, sound.Tap, func() {
				if i != *active {
					*active = i
					root.SetChanged()
					kit.Log("Rail", "selected", "index", i)
				}
			})
		}
	})
}
