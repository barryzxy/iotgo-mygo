package data

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A tall DataTable builds only the rows in view.
func TestDataTableVirtual(t *testing.T) {
	cols := []Column{{Title: "Name"}}
	tt := ui.NewTester(func(c *ui.Context) {
		cell := func(r, _ int) { ui.Text(c, fmt.Sprintf("Row %d", r)) }
		DataTable(c, "Rows", cols, 5000, nil, cell, DataTableOptions{Height: 240})
	}, 360, 320)
	tt.Frame()
	if !tt.HasText("Row 0") || tt.HasText("Row 4999") {
		t.Errorf("not windowed: %d texts", len(tt.Texts()))
	}
}

// A tall TreeTable windows its flattened rows.
func TestTreeTableVirtual(t *testing.T) {
	rows := make([]TreeRow, 5000)
	for i := range rows {
		rows[i] = TreeRow{Cells: []string{fmt.Sprintf("Node %d", i)}}
	}
	var open ui.Selection[string]
	cols := []Column{{Title: "Name"}}
	tt := ui.NewTester(func(c *ui.Context) {
		TreeTable(c, "Tree", cols, rows, &open, TreeTableOptions{Height: 240})
	}, 360, 320)
	tt.Frame()
	if !tt.HasText("Node 0") || tt.HasText("Node 4999") {
		t.Errorf("not windowed: %d texts", len(tt.Texts()))
	}
}
