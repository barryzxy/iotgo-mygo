package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictureOptions tune a Picture.
type PictureOptions struct {
	// Fit is Contain, Cover or FillBox.
	Fit ui.Fit
}

// Picture is a rounded fading image with Fit.
func Picture(image *ui.Bitmap, o PictureOptions) ui.Element {
	c := ui.Current()
	if image == nil || o.Fit < ui.Contain || o.Fit > ui.FillBox {
		panic("display: Picture needs an image and valid fit")
	}
	img := ui.Image(image).Fit(o.Fit).Style(s.Radius(ui.Untrack(c.Theme).Radius), s.Overflow(s.Clip)).ContentTransition(ui.ContentTransition{})
	return kit.Arrive(img, s.Transform{}, 0)
}
