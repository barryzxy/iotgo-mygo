package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestRenderNumberGroup checks thousands separators, sign and fraction handling.
func TestRenderNumberGroup(t *testing.T) {
	cases := []struct {
		format string
		v      float64
		group  bool
		want   string
	}{
		{"%.0f", 1234567, true, "1,234,567"},
		{"%.0f", 999, true, "999"},
		{"%.2f", 1234.5, true, "1,234.50"},
		{"%.0f", -1000000, true, "-1,000,000"},
		{"%.0f", 1234567, false, "1234567"},
	}
	for _, tc := range cases {
		if got := renderNumber(tc.format, tc.v, tc.group); got != tc.want {
			t.Errorf("renderNumber(%q, %v, %v) = %q, want %q", tc.format, tc.v, tc.group, got, tc.want)
		}
	}
}

// TestNumberTickerGroupedLabel checks a grouped ticker exposes a comma label.
func TestNumberTickerGroupedLabel(t *testing.T) {
	val := ui.NewSignal(2500000.0)
	tt := uitest.Open(t, func() {
		NumberTicker(val.Get, NumberTickerOptions{Group: true})
	}, 240, 60)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("2,500,000") {
		t.Errorf("grouped number missing from render: %q", tt.Texts())
	}
	// The ticker follows its source, so a second value has to regroup too.
	val.Set(1234567)
	tt.Advance(2 * time.Second)
	if !tt.HasText("1,234,567") {
		t.Errorf("regrouped number missing from render: %q", tt.Texts())
	}
	quiet(t, tt)
}
