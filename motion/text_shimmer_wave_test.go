package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTextShimmerWave(t *testing.T) {
	tt := uitest.Open(t, func() {
		TextShimmer("CRYCHIC", TextShimmerOptions{Variant: ShimmerWave})
	}, 300, 80)
	tt.Frame()
	before := append(tt.Image().Pix[:0:0], tt.Image().Pix...)
	tt.Advance(160 * time.Millisecond)
	if string(before) == string(tt.Image().Pix) {
		t.Error("wave variant did not animate between frames")
	}
	// The band default must still move too (no regression on the original path).
	band := uitest.Open(t, func() {
		TextShimmer("CRYCHIC", TextShimmerOptions{})
	}, 300, 80)
	band.Frame()
	p0 := append(band.Image().Pix[:0:0], band.Image().Pix...)
	band.Advance(160 * time.Millisecond)
	if string(p0) == string(band.Image().Pix) {
		t.Error("band default stopped animating after the variant merge")
	}
	quiet(t, tt)

	quiet(t, band)

}

func TestTextShimmerWaveReduceMotion(t *testing.T) {
	tt := uitest.Open(t, func() {
		TextShimmer("CRYCHIC", TextShimmerOptions{Variant: ShimmerWave})
	}, 300, 80)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	first := append(tt.Image().Pix[:0:0], tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if string(first) != string(tt.Image().Pix) {
		t.Error("wave variant animated under reduce motion")
	}
	if tt.FrameRequested() {
		t.Error("wave variant kept a frame pending under reduce motion")
	}
	quiet(t, tt)

}
