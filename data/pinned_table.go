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
	t := ui.Untrack(c.Theme)
	h := t.Space(10)
	root := frame(label).Style(s.Direction(s.Horizontal), s.Align(s.Start))
	part := func(cs []Column, first int) {
		line(ui.Row().Style(s.Background(s.Palette.Surface), s.Height(h)), cs, nil, func(i int) {
			kit.Muted(cs[i].Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.SingleLine(true))
		})
		for r := range n {
			line(hovered(nil).Style(s.Height(h)), cs, nil, func(i int) { cell(r, first+i) }).Key(r)
		}
	}
	return root.Children(func() {
		// A border's sides are one width in 1.0: the end side is the right
		// one on a left-to-right page, and the logical edges swap it.
		ui.Column().Style(s.NoShrink(true), s.BorderColor(s.Palette.Border), s.BorderWidth(s.Pad(0, 1, 0, 0).Logical())).Children(func() { part(cols[:1], 0) })
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1)).Children(func() {
			ui.Column().Children(func() { part(cols[1:], 1) })
		})
	})
}
