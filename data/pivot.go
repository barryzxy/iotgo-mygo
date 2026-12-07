package data

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Record is a value at a row and column.
type Record struct {
	Row, Col string
	Value    float64
}

// PivotOptions tune a Pivot.
type PivotOptions struct {
	// Total heads the sums; Format prints a value.
	Total, Format string
}

// Pivot sums records by row and column.
func Pivot(label string, records []Record, o PivotOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(records) == 0 {
		panic(fmt.Sprintf("data: Pivot %q needs records", label))
	}
	def(&o.Total, "Total")
	def(&o.Format, "%.0f")
	var rows, cols []string
	sums := map[[2]string]float64{}
	for _, r := range records {
		if r.Row == "" || r.Col == "" || math.IsNaN(r.Value) || math.IsInf(r.Value, 0) {
			panic(fmt.Sprintf("data: Pivot %q records need a row, a column and a finite value", label))
		}
		if !slices.Contains(rows, r.Row) {
			rows = append(rows, r.Row)
		}
		if !slices.Contains(cols, r.Col) {
			cols = append(cols, r.Col)
		}
		sums[[2]string{r.Row, r.Col}] += r.Value
	}
	t := c.Theme()
	heads := []Column{{Title: label, Width: t.Space(32)}}
	for _, col := range cols {
		heads = append(heads, Column{Title: col, End: true})
	}
	heads = append(heads, Column{Title: o.Total, End: true})
	// total sums row ("" all) over col (-1 all).
	total := func(row string, col int) float64 {
		s := 0.0
		for _, r := range rows {
			for j, name := range cols {
				if (row == "" || r == row) && (col < 0 || j == col) {
					s += sums[[2]string{r, name}]
				}
			}
		}
		return s
	}
	root := frame(label)
	root.Children(func() {
		head(root, "Pivot", heads, nil, nil)
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for r, name := range append(slices.Clone(rows), "") {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(r)
			line(hovered(false), heads, nil, func(col int) {
				text := ""
				switch {
				case col == 0 && name == "":
					text = o.Total
				case col == 0:
					text = name
				case col == len(heads)-1:
					text = fmt.Sprintf(o.Format, total(name, -1))
				default:
					text = fmt.Sprintf(o.Format, total(name, col-1))
				}
				cell := ui.Text(text).Style(style.SingleLine(true))
				if name == "" || col == len(heads)-1 {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					cell.Bold()
				}
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(cell, style.Transform{}, time.Duration(r+col)*25*time.Millisecond)
			})
		}
	})
	return root
}
