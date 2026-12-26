package data

import (
	"fmt"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// A tall Table builds only the rows in view.
func TestDataTableVirtual(t *testing.T) {
	cols := []Column{{Title: "Name"}}
	tt := uitest.Open(t, func() {
		cell := func(r, _ int) { ui.Textf("Row %d", r) }
		Table("Rows", cols, 5000, nil, cell, TableOptions{Height: 240})
	}, 360, 320)
	tt.Frame()
	if !tt.HasText("Row 0") || tt.HasText("Row 4999") {
		t.Errorf("not windowed: %d texts", len(tt.Texts()))
	}
	quiet(t, tt)
}

// A tall TreeTable windows its flattened rows.
func TestTreeTableVirtual(t *testing.T) {
	rows := make([]TreeRow, 5000)
	for i := range rows {
		rows[i] = TreeRow{Cells: []string{fmt.Sprintf("Node %d", i)}}
	}
	// The open set is a ui.Set in 1.0: paths the user folded out.
	open := ui.NewSet[string]()
	cols := []Column{{Title: "Name"}}
	tt := uitest.Open(t, func() {
		TreeTable("Tree", cols, rows, open, TreeTableOptions{Height: 240})
	}, 360, 320)
	tt.Frame()
	if !tt.HasText("Node 0") || tt.HasText("Node 4999") {
		t.Errorf("not windowed: %d texts", len(tt.Texts()))
	}
	quiet(t, tt)
}
