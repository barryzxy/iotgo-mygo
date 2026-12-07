package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is a label, a whole value and a unit.
type Stat struct {
	Label string
	Value int64
	Unit  string
}

// StatList shows label and value rows; values roll.
func StatList(label string, stats []Stat) ui.Element {
	c := ui.Current()
	if label == "" || len(stats) == 0 {
		panic(fmt.Sprintf("data: StatList %q needs stats", label))
	}
	var names []string
	for _, s := range stats {
		names = append(names, s.Label)
	}
	unique("StatList", label, names)
	t := c.Theme()
	root := frame(label).Dividers(style.Rule{Width: 1, Color: style.Palette.Border})
	return root.Children(func() {
		for _, s := range stats {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s.Label)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(theme.InsetRow.Pad())).Children(func() {
				kit.Muted(s.Label).Style(style.Grow(1))
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				motion.RollingDigits(s.Value).Style(style.FontSize(t.Rem(1)))
				if s.Unit != "" {
					kit.Muted(s.Unit)
				}
			})
		}
	})
}
