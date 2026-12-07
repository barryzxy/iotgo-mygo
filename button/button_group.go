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
			idx := i
			b.Style(s.Dynamic(func() s.Attr {
				if idx == *selected {
					return s.Of(
						s.Background(s.Palette.Accent.Alpha(0.14)),
						s.TextColor(s.Palette.Accent),
					)
				}
				return s.Of(
					surface(s.Palette.Background, s.Palette.SurfaceHover, s.Palette.SurfacePressed),
					s.TextColor(s.Palette.Text),
				)
			})).
				Children(func() { ui.Text(item).Style(s.SingleLine(true)) })
			kit.Click(b, sound.Tap, func() {
				if i != *selected {
					*selected = i
					kit.Log("ButtonGroup", "selected", "index", i)
				}
			})
		}
	})
}
