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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.AspectRatio(o.Ratio), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		// 远端图自带的占位就在它里面，这里只把它摆进第一格。
		netimage.Image(url, netimage.Options{
			Placeholder: s.Palette.SurfaceHover,
			Fit:         o.Fit,
			MaxSide:     o.MaxSide,
			NoFade:      o.NoFade,
		}).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill))
	})
}
