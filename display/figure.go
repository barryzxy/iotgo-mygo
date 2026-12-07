package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Figure is an image with a caption fading in.
func Figure(image *ui.Bitmap, caption string) ui.Element {
	c := ui.Current()
	if image == nil {
		panic("display: Figure needs an image")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Children(func() {
		Picture(image, PictureOptions{})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Arrive(kit.Muted(caption).Style(s.FontSize(t.Rem(0.85))), s.Transform{}, 60*time.Millisecond)
	})
}
