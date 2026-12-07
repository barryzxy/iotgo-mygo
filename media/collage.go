package media

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CollageOptions tune a Collage.
type CollageOptions struct {
	// Gap between images; zero gives the default.
	Gap float32
	// Height of the collage; zero gives the default.
	Height float32
}

// Collage sets one large image beside the rest.
func Collage(label string, images []*ui.Bitmap, o CollageOptions) ui.Element {
	c := ui.Current()
	pictures("Collage", label, images)
	t := c.Theme()
	size("Collage", label, &o.Gap, t.Space(2))
	size("Collage", label, &o.Height, t.Space(64))
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(o.Gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Height(o.Height), s.Gap(o.Gap)).Label(label)
	tile := func(i int) ui.Element {
		e := ui.Box().Style(s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() { ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		return kit.Arrive(e, s.Transform{Scale: 0.96}, time.Duration(i)*50*time.Millisecond)
	}
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(0)
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		tile(0).Style(s.Grow(2), s.Basis(0), s.Height(o.Height))
		if len(images) == 1 {
			return
		}
		c.Key("rest")
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(o.Gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(o.Height), s.Gap(o.Gap)).Children(func() {
			for i := 1; i < len(images); i++ {
				c.Key(i)
				tile(i).Style(s.Width(s.Fill), s.Grow(1), s.Basis(0))
			}
		})
	})
}
