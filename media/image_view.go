package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageViewOptions tune an ImageView.
type ImageViewOptions struct {
	// Ratio is width over height; zero gives 4:3.
	Ratio float32
	// Fit is Contain, Cover or FillBox.
	Fit ui.Fit
}

// ImageView fades an image in; nil shows a loading placeholder.
func ImageView(label string, image *ui.Bitmap, o ImageViewOptions) ui.Element {
	c := ui.Current()
	if label == "" || o.Fit < ui.Contain || o.Fit > ui.FillBox {
		panic(fmt.Sprintf("media: ImageView %q needs a label and a valid fit", label))
	}
	size("ImageView", label, &o.Ratio, 4.0/3)
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.AspectRatio(o.Ratio), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		// 图有没有是建件时定下的，所以两支都是常量分支；占位只留给真还在等的人。
		if image == nil {
			feedback.Skeleton().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Radius(0)).Key("wait")
			return
		}
		img := ui.Image(image).Fit(o.Fit).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill)).Key("image")
		kit.Arrive(img, s.Transform{Scale: 1.02}, 0)
	})
}
