package data

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ranked is a label and a value, zero or more.
type Ranked struct {
	Label string
	Value float64
}

// RankListOptions tune a RankList.
type RankListOptions struct {
	// Format prints a value; "%g" when empty.
	Format string
}

// RankList ranks rows with bars by value; bars grow.
func RankList(label string, items []Ranked, o RankListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 {
		panic(fmt.Sprintf("data: RankList %q needs items", label))
	}
	var names []string
	top := 0.0
	for _, it := range items {
		if !finite64(it.Value) || it.Value < 0 {
			panic(fmt.Sprintf("data: RankList %q values must be finite and not negative", label))
		}
		names = append(names, it.Label)
		top = max(top, it.Value)
	}
	unique("RankList", label, names)
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, it := range items {
			frac := float32(0)
			if top > 0 {
				frac = float32(it.Value / top)
			}
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Key(it.Label)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				kit.Numeric(strconv.Itoa(i+1)).Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(5)), s.NoShrink(true))
				ui.Text(it.Label).Style(s.Width(t.Space(28)), s.NoShrink(true), s.SingleLine(true))
				bar(it.Label, frac, s.Palette.Accent)
				kit.Numeric(fmt.Sprintf(o.Format, it.Value)).Style(s.Width(t.Space(14)), s.NoShrink(true), s.TextAlign(s.End))
			})
		}
	})
}
