package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DescriptionList fades in key and value rows with dividers.
func DescriptionList(items []KeyValuePair) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius)).Children(func() {
		for i, item := range items {
			row := ui.Column().Key(i).Style(s.Width(s.Fill))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				if i > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				}
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad())).Children(func() {
					// TODO(mygo 1.0): .Width(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(item.Key).Style(s.Width(t.Rem(10)))
					ui.Text(item.Value).Style(s.Grow(1))
				})
			})
		}
	})
}
