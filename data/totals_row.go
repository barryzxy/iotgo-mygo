package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TotalsRowOptions tune a TotalsRow.
type TotalsRowOptions struct {
	// Total heads the first column.
	Total string
}

// TotalsRow is a footer of column sums; digits roll.
func TotalsRow(label string, cols []Column, sums []int64, o TotalsRowOptions) ui.Element {
	c := ui.Current()
	columns("TotalsRow", label, cols)
	if len(sums) != len(cols)-1 {
		panic(fmt.Sprintf("data: TotalsRow %q needs a sum per column after the first", label))
	}
	def(&o.Total, "Total")
	t := c.Theme()
	root := ui.Row().Style(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleGroup).Label(label)
	return line(root, cols, nil, func(col int) {
		if col == 0 {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold))
			return
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		motion.RollingDigits(sums[col-1]).Style(s.FontSize(t.Rem(1)))
	})
}
