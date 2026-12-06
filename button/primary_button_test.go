package button

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPrimaryButtonMatchesSolid(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if PrimaryButton(c, "Save").Clicked() {
			clicks++
		}
	}, 200, 80)
	if !tt.HasText("Save") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicks %d, want the click Solid would report", clicks)
	}
}
