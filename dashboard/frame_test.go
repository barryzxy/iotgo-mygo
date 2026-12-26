package dashboard

import (
	"math"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 带便签的头行里菜单仍在原处：点刷新照样重做正文。
func TestWidgetFrameMenuSurvivesNote(t *testing.T) {
	runs := 0
	tt := uitest.Open(t, padded(func() {
		WidgetFrame("Signups", WidgetFrameOptions{Note: "Updated 2m ago"}, func() {
			runs++
			ui.Text("1,246")
		})
	}), 500, 300)
	settles(t, tt)
	if runs != 1 {
		t.Fatalf("body ran %d times, want 1", runs)
	}
	click(t, tt, "Widget actions")
	if err := tt.ChooseMenuItem("Refresh"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if runs != 2 {
		t.Errorf("refresh after a note: body ran %d times, want 2", runs)
	}
}

func TestMRRNetIsExact(t *testing.T) {
	for _, tc := range []struct {
		new, expansion, churn float64
		want                  string
	}{
		{1 << 53, 1, 1 << 53, "Net new +USD 1.00"},
		{1e308, 1e308, 1e308, "Net new +USD"},
	} {
		tt := uitest.Open(t, padded(func() { MRR(1000, tc.new, tc.expansion, tc.churn, "USD", MRROptions{}) }), 500, 400)
		settles(t, tt)
		found := false
		for _, s := range tt.Texts() {
			if strings.HasPrefix(s, tc.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("MRR %g+%g-%g: texts %q, want %q", tc.new, tc.expansion, tc.churn, tt.Texts(), tc.want)
		}
	}
	panicsSaying(t, `"MRR" net overflows`, func() { MRR(0, math.MaxFloat64, math.MaxFloat64, 0, "USD", MRROptions{}) })
}

func TestWidgetFramePanicNamesTitle(t *testing.T) {
	panicsSaying(t, `"Revenue"`, func() { WidgetFrame("Revenue", WidgetFrameOptions{}, nil) })
}
