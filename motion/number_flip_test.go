package motion

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// TestFlipParse is skipped: MyGo 1.0 NumberFlip uses ContentTransition, not flipParse.
func TestFlipParse(t *testing.T) {
	t.Skip("MyGo 1.0: per-glyph flipParse helpers removed; see TestNumberFlipRolls")
}

// TestFlipFell is skipped: MyGo 1.0 NumberFlip uses ContentTransition, not flipFell.
func TestFlipFell(t *testing.T) {
	t.Skip("MyGo 1.0: per-glyph flipFell helpers removed; see TestNumberFlipRolls")
}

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
