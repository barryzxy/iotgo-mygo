package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestPrimarySplitButtonMatchesSplitButton(t *testing.T) {
	sel, clicks := 0, 0
	tt := uitest.Open(t, func() {
		_, main := PrimarySplitButton("Save", []string{"Save As…", "Save All"}, &sel)
		kit.Click(main, sound.Tap, func() {
			clicks++
		})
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
		ui.Render(func() {
			PrimarySplitButton("Save", nil, &sel)
		}, 300, 80, 1)
	})
	quiet(t, tt)
}
