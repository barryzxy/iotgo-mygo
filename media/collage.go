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
	t := ui.Untrack(c.Theme)
	size("Collage", label, &o.Gap, t.Space(2))
	size("Collage", label, &o.Height, t.Space(64))
	root := ui.Row().Style(s.Width(s.Fill), s.Height(o.Height), s.Gap(o.Gap)).Label(label)
	tile := func(i int) ui.Element {
		e := ui.Box().Style(s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() { ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
		return kit.Arrive(e, s.Transform{Scale: 0.96}, time.Duration(i)*50*time.Millisecond)
	}
	return root.Children(func() {
		tile(0).Style(s.Grow(2), s.Basis(0), s.Height(o.Height)).Key(0)

		if len(images) == 1 {
			return
		}
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(o.Height), s.Gap(o.Gap)).Children(func() {
			for i := 1; i < len(images); i++ {
				tile(i).Style(s.Width(s.Fill), s.Grow(1), s.Basis(0)).Key(i)

			}
		}).Key("rest")
	})
}
