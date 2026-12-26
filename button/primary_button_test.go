package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
)

func TestPrimaryButtonMatchesSolid(t *testing.T) {
	clicks := 0
	tt := uitest.Open(t, func() {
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
