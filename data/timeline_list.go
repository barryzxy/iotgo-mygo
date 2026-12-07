package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Moment is a dated title and text.
type Moment struct{ Date, Title, Text string }

// TimelineList lays dated rows on a line; they stagger in.
func TimelineList(label string, moments []Moment) ui.Element {
	c := ui.Current()
	if label == "" || len(moments) == 0 {
		panic(fmt.Sprintf("data: TimelineList %q needs moments", label))
	}
	for _, m := range moments {
		if m.Date == "" || m.Title == "" {
			panic(fmt.Sprintf("data: TimelineList %q moments need a date and title", label))
		}
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, m := range moments {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{X: t.Space(-3)}, time.Duration(i)*60*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(m.Date).Style(s.Width(t.Space(24)), s.NoShrink(true), s.TextAlign(s.End), s.Padding(t.Space(0.5), 0, 0, 0))
				// TODO(mygo 1.0): .Width(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(t.Space(3)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(3), t.Space(3)).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Accent), s.Margin(t.Space(1), 0, 0, 0))
					if i < len(moments)-1 {
						ui.Box().Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5)), s.Padding(0, 0, t.Space(4), 0)).Children(func() {
					ui.Text(m.Title).Style(s.FontWeight(s.Bold))
					if m.Text != "" {
						kit.Muted(m.Text)
					}
				})
			})
		}
	})
}
