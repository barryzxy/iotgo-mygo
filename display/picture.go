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
	// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	img := ui.Image(image).Fit(o.Fit).Style(s.Radius(c.Theme().Radius), s.Overflow(s.Clip)).ContentTransition(ui.ContentTransition{})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(img, s.Transform{}, 0)
}
