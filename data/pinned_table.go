package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinnedTable fixes the first column; the rest scroll sideways.
func PinnedTable(label string, cols []Column, n int, cell func(row, col int)) ui.Element {
	c := ui.Current()
	columns("PinnedTable", label, cols)
	if len(cols) < 2 || n < 0 || cell == nil {
		panic(fmt.Sprintf("data: PinnedTable %q needs two columns, a row count and cells", label))
	}
	for _, col := range cols {
		if col.Width == 0 {
			panic(fmt.Sprintf("data: PinnedTable %q columns need widths", label))
		}
	}
	t := c.Theme()
	h := t.Space(10)
	root := frame(label).Style(s.Direction(s.Horizontal), s.Align(s.Start))
	part := func(cs []Column, first int) {
		// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line(ui.Row().Style(s.Background(s.Palette.Surface), s.Height(h)), cs, nil, func(i int) {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(cs[i].Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.SingleLine(true))
		})
		for r := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(r)
			// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			line(hovered(false).Style(s.Height(h)), cs, nil, func(i int) { cell(r, first+i) })
		}
	}
	return root.Children(func() {
		// TODO(mygo 1.0): a border's sides are an attribute in 1.0: s.BorderWidth(s.Pad(top, end, bottom, start).Logical()) for sides that swap right to left
		ui.Column().Style(s.NoShrink(true), s.BorderColor(s.Palette.Border)).BorderEndWidth(1).Children(func() { part(cols[:1], 0) })
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1)).Children(func() {
			ui.Column().Children(func() { part(cols[1:], 1) })
		})
	})
}
