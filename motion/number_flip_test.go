package motion

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// TestFlipParse checks a formatted value reads as its number, else fails.
func TestFlipParse(t *testing.T) {
	if f, ok := flipParse("1,234.50"); !ok || f != 1234.5 {
		t.Errorf("parsed %v %v", f, ok)
	}
	if f, ok := flipParse("-42%"); !ok || f != -42 {
		t.Errorf("negative %v %v", f, ok)
	}
	if _, ok := flipParse("N/A"); ok {
		t.Error("a non-number should not parse")
	}
}

// TestFlipFell checks direction reads the numbers, not the string order.
func TestFlipFell(t *testing.T) {
	if !flipFell("999", "1,000") {
		t.Error("a decrease should fall")
	}
	if flipFell("1,000", "999") {
		t.Error("an increase should rise")
	}
	if flipFell("ab", "ba") {
		t.Error("non-numbers default to rising")
	}
}

// TestNumberFlipRolls checks a changing value animates to rest and keeps its label.
func TestNumberFlipRolls(t *testing.T) {
	val := "1,000"
	tt := ui.NewTester(func(c *ui.Context) {
		NumberFlip(c, NumberFlipOptions{Value: val, Role: theme.RoleH2, Label: "count"})
	}, 200, 80)
	find(t, tt, "count")
	val = "999"
	tt.Frame()
	settles(t, tt, "NumberFlip roll")
}
