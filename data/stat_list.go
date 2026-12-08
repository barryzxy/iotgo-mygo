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
	t := ui.Untrack(c.Theme)
	root := frame(label).Dividers(style.Rule{Width: 1, Color: style.Palette.Border})
	return root.Children(func() {
		for _, s := range stats {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(theme.InsetRow.Pad())).Children(func() {
				kit.Muted(s.Label).Style(style.Grow(1))
				// The digits roll to the value as it paints: 1.0's rolling
				// digits read a function, so a stat the app changes still turns.
				motion.RollingDigits(func() int64 { return s.Value }).Style(style.FontSize(t.Rem(1)))
				if s.Unit != "" {
					kit.Muted(s.Unit)
				}
			}).Key(s.Label)
		}
	})
}
