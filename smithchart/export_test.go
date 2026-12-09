package smithchart

import (
	"testing"
)

// TestPaletteForExportUsesScheme 导出预设生成非空且区别于默认的 palette。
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

// TestPictureWithOptionsScaled PictureWithOptions 2× 缩放渲染不 panic。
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
