package button

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPrimarySplitButtonMatchesSplitButton(t *testing.T) {
	sel, clicks := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		_, main := PrimarySplitButton(c, "Save", []string{"Save As…", "Save All"}, &sel)
		if main.Clicked() {
			clicks++
		}
	}, 300, 80)
	if !tt.HasText("Save") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicks %d, want the click SplitButton would report", clicks)
	}
	panics(t, "no targets", func() {
		ui.Render(func(c *ui.Context) {
			PrimarySplitButton(c, "Save", nil, &sel)
		}, 300, 80, 1)
	})
}
