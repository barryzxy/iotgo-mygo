package smithchart

import (
	"testing"
)

// TestPictureRendersAFrame 未接 picker 时 Picture 渲染一帧不 panic。
func TestPictureRendersAFrame(t *testing.T) {
	img := Picture(240, 240, Props{
		Points: []Point{{Z: Z{R: 2, X: 0.5}, VSWR: true}},
		Labels: Labels{Rings: true, Resistance: true},
		Label:  "export",
	})
	b := img.Bounds()
	if b.Dx() != 240 || b.Dy() != 240 {
		t.Fatalf("bounds %v", b)
	}
}
