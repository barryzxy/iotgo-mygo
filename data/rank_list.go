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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, it := range items {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(it.Label)
			frac := float32(0)
			if top > 0 {
				frac = float32(it.Value / top)
			}
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(i+1)).Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(5)), s.NoShrink(true))
				// TODO(mygo 1.0): .Width(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(it.Label).Style(s.Width(t.Space(28)), s.NoShrink(true), s.SingleLine(true))
				bar(it.Label, frac, s.Palette.Accent)
				// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Format, it.Value)).Style(s.Width(t.Space(14)), s.NoShrink(true), s.TextAlign(s.End))
			})
		}
	})
}
