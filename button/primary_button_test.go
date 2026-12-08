package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestPrimaryButtonMatchesSolid(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		kit.Click(PrimaryButton("Save"), sound.Tap, func() {
			clicks++
		})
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
	quiet(t, tt)
}
