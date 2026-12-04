package data

import "testing"

// displayText evaluates =-prefixed cells against the grid.
func TestDisplayFormula(t *testing.T) {
	cells := [][]string{
		{"2", "3", "=A1+B1"},
		{"4", "5", "=SUM(A1:B2)"},
	}
	if got := displayText(cells, 0, 2); got != "5" {
		t.Errorf("A1+B1 = %q want 5", got)
	}
	if got := displayText(cells, 1, 2); got != "14" {
		t.Errorf("SUM = %q want 14", got)
	}
	if got := displayText(cells, 0, 0); got != "2" {
		t.Errorf("plain cell = %q want 2", got)
	}
}

// A self reference is a cycle, shown as an error.
func TestDisplayCycle(t *testing.T) {
	cells := [][]string{{"=A1+1"}}
	if got := displayText(cells, 0, 0); got != "#ERR" {
		t.Errorf("cycle = %q want #ERR", got)
	}
}

// Nested formulas resolve through their dependencies.
func TestDisplayNested(t *testing.T) {
	cells := [][]string{{"10", "=A1*2", "=B1+A1"}}
	if got := displayText(cells, 0, 2); got != "30" {
		t.Errorf("nested = %q want 30", got)
	}
}
