package choice

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

func TestSegmentedDelegatesToSegments(t *testing.T) {
	view := 0
	tt := uitest.Open(t, func() {
		Segmented("Span", []string{"Day", "Week", "Month"}, &view)
	}, 400, 80)
	click(t, tt, "Week")
	if view != 1 {
		t.Fatalf("view %d", view)
	}
	settles(t, tt, "Segmented thumb")
	quiet(t, tt)
}
