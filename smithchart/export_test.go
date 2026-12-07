package smithchart

import (
	"testing"
)

// Export presets build a non-empty palette distinct from the default.
func TestPaletteForExportUsesScheme(t *testing.T) {
	def := PaletteForExport(PictureOptions{})
	rep := PaletteForExport(PresetReport)
	if rep.Trace == def.Trace && PresetReport.Scheme != 0 {
		t.Fatal("report preset should change trace ink")
	}
	if rep.Disk.A == 0 {
		t.Fatal("export palette needs a disk colour")
	}
}

// PictureWithOptions renders at 2× without panicking.
func TestPictureWithOptionsScaled(t *testing.T) {
	img := PictureWithOptions(200, 200, Props{
		Points:      []Point{{Z: Z{R: 1.2, X: 0.2}, VSWR: true}},
		ReferenceZ0: 50,
		Label:       "export",
	}, PresetReport)
	b := img.Bounds()
	if b.Dx() < 400 || b.Dy() < 400 {
		t.Fatalf("scaled bounds %v", b)
	}
}
