package media

import (
	"fmt"
	"time"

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
	t := c.Theme()
	// TODO(mygo 1.0): .AspectRatio(o.Ratio) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.AspectRatio(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.AspectRatio(o.Ratio), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		if image == nil {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("wait")
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			feedback.Skeleton().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Radius(0)).
				Transition(ui.ElementTransition{Duration: 250 * time.Millisecond, Exit: &ui.Motion{}})
			return
		}
		c.Key("image")
		img := ui.Image(image).Fit(o.Fit).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(img, s.Transform{Scale: 1.02}, 0)
	})
}
