package diagram

import (
	"context"

	pele "github.com/Broderick-Westrope/pele-go"
	_ "github.com/Broderick-Westrope/pele-go/all"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// measurer measures labels in the fonts that draw them.
type measurer struct{ font string }

func (m measurer) Width(text string, size float64, ps pele.Style) float64 {
	f := ui.Font{Family: m.font, Size: float32(size), Italic: ps&pele.Italic != 0}
	if ps&pele.Mono != 0 {
		f.Family = "monospace"
	}
	if ps&(pele.Sub|pele.Sup) != 0 {
		f.Size /= 1.2
	}
	if ps&pele.Bold != 0 {
		f.Weight = bold
	}
	attrs := mygostyle.Of(mygostyle.Font(f.Family), mygostyle.FontSize(f.Size), mygostyle.FontWeight(mygostyle.Weight(f.Weight)), mygostyle.Italic(f.Italic))
	return float64(ui.ShapeText(text, attrs, 0).Width)
}

// render lays Mermaid source out and reads the drawing.
func render(source string, pal palette, size float32, font string) (*scene, error) {
	off := false
	res, err := pele.Render(context.Background(), source, pele.Options{
		Measurer: measurer{font}, FontSize: pele.Ptr(float64(size)), Links: &off, Images: &off})
	if err != nil {
		return nil, err
	}
	return parse(res.SVG, pal, size, font)
}
