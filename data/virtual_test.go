package data

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A tall Table builds only the rows in view.
func TestDataTableVirtual(t *testing.T) {
	cols := []Column{{Title: "Name"}}
	tt := ui.NewTester(func() {
		cell := func(r, _ int) { ui.Textf("Row %d", r) }
		Table("Rows", cols, 5000, nil, cell, TableOptions{Height: 240})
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
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	cols := []Column{{Title: "Name"}}
	tt := ui.NewTester(func() {
		TreeTable("Tree", cols, rows, &open, TreeTableOptions{Height: 240})
	}, 360, 320)
	tt.Frame()
	if !tt.HasText("Node 0") || tt.HasText("Node 4999") {
		t.Errorf("not windowed: %d texts", len(tt.Texts()))
	}
}
