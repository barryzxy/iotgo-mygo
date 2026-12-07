package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonGroup joins buttons and selects one with a tap cue.
func ButtonGroup(items []string, selected *int) ui.Element {
	c := ui.Current()
	if len(items) == 0 || selected == nil || *selected < 0 || *selected >= len(items) {
		panic("button: ButtonGroup needs items and a valid selection")
	}
	t := c.Theme()
	root := ui.Row().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		for i, item := range items {
			b := textBase(item).Key(i)
			switch {
			case len(items) == 1:
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Radius(t.Radius)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			case i == 0:
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Radius(t.Radius, 0, 0, t.Radius)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			case i == len(items)-1:
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Radius(0, t.Radius, t.Radius, 0)).Style(s.BorderWidth(1, 0, 1, 1)).Style(s.BorderColor(s.Palette.Border))
			default:
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Radius(0)).Style(s.BorderWidth(1, 0, 1, 1)).Style(s.BorderColor(s.Palette.Border))
			}
			bg, fg := s.Palette.Background, s.Palette.Text
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if i == *selected {
				bg, fg = s.Palette.Accent.Alpha(0.14), s.Palette.Accent
			} else if b.Pressed() {
				bg = s.Palette.SurfacePressed
			} else if b.Hovered() {
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
				Children(func() { ui.Text(item).Style(s.SingleLine(true)) })
			kit.Click(b, sound.Tap, func() {
				if i != *selected {
					*selected = i
					root.SetChanged()
					kit.Log("ButtonGroup", "selected", "index", i)
				}
			})
		}
	})
}
