package media

import (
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
func NetImage(c *ui.Context, label string, url string, o NetImageOptions) ui.Element {
	if label == "" || url == "" {
		panic("media: NetImage needs a label and a url")
	}
	if o.Fit < ui.Contain || o.Fit > ui.FillBox {
		o.Fit = ui.Cover
	}
	size("NetImage", label, &o.Ratio, 1)
	t := c.Theme()
	root := ui.Grid(c).Columns(1).RowTracks(ui.Fr(1)).FillWidth().AspectRatio(o.Ratio).Radius(t.Radius).Clip().Background(t.Surface).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		netimage.Image(c, url, netimage.Options{
			Placeholder: t.SurfaceHover,
			Fit:         o.Fit,
			MaxSide:     o.MaxSide,
			NoFade:      o.NoFade,
		}).ColumnStart(1).RowStart(1).Fill()
	})
}
