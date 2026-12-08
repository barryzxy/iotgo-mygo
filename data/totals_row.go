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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleGroup).Label(label)
	return line(root, cols, nil, func(col int) {
		if col == 0 {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold))
			return
		}
		// The digits roll to the sum as it paints, so a footer the app
		// updates from the outside still turns.
		motion.RollingDigits(func() int64 { return sums[col-1] }).Style(s.FontSize(t.Rem(1)))
	})
}
