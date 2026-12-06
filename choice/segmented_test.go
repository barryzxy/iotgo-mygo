package choice

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSegmentedDelegatesToSegments(t *testing.T) {
	view := 0
	tt := ui.NewTester(func(c *ui.Context) {
		Segmented(c, "Span", []string{"Day", "Week", "Month"}, &view)
	}, 400, 80)
	click(t, tt, "Week")
	if view != 1 {
		t.Fatalf("view %d", view)
	}
	settles(t, tt, "Segmented thumb")
}
