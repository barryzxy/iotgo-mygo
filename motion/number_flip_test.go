package motion

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// TestNumberFlipRolls checks a changing value animates to rest and keeps its label.
func TestNumberFlipRolls(t *testing.T) {
	val := "1,000"
	tt := ui.NewTester(func() {
		NumberFlip(NumberFlipOptions{Value: val, Role: theme.RoleH2, Label: "count"})
	}, 200, 80)
	find(t, tt, "count")
	val = "999"
	tt.Frame()
	settles(t, tt, "NumberFlip roll")
	quiet(t, tt)
}
