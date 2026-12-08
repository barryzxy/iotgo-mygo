package media

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// NetImageOptions tune a NetImage.
type NetImageOptions struct {
	// Ratio is width over height; zero gives square.
	Ratio float32
	// Fit is Contain, Cover or FillBox.
	Fit ui.Fit
	// MaxSide caps the decoded edge; zero uses the default.
	MaxSide int
	// NoFade keeps the image from fading in.
	NoFade bool
}

// NetImage draws a remote image over a themed placeholder.
func NetImage(label string, url string, o NetImageOptions) ui.Element {
	c := ui.Current()
	if label == "" || url == "" {
		panic("media: NetImage needs a label and a url")
	}
	if o.Fit < ui.Contain || o.Fit > ui.FillBox {
		o.Fit = ui.Cover
	}
	size("NetImage", label, &o.Ratio, 1)
	t := c.Theme()
	// TODO(mygo 1.0): .AspectRatio(o.Ratio) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.AspectRatio(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.AspectRatio(o.Ratio), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		netimage.Image(url, netimage.Options{
			Placeholder: s.Palette.SurfaceHover,
			Fit:         o.Fit,
			MaxSide:     o.MaxSide,
			NoFade:      o.NoFade,
		}).ColumnStart(1).RowStart(1).Fill()
	})
}
