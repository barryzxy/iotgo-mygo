package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PhotoGridOptions tune a PhotoGrid.
type PhotoGridOptions struct {
	// Columns per row; zero gives 3.
	Columns int
}

// PhotoGrid lays out mixed sizes; tiles lift.
func PhotoGrid(label string, images []*ui.Bitmap, o PhotoGridOptions) ui.Element {
	c := ui.Current()
	pictures("PhotoGrid", label, images)
	if o.Columns < 0 {
		panic(fmt.Sprintf("media: PhotoGrid %q columns must not be negative", label))
	}
	if o.Columns == 0 {
		o.Columns = 3
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Columns(o.Columns) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		for i, img := range images {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			tile := ui.Box().Style(s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface))
			if o.Columns > 1 && i%6 == 0 {
				// TODO(mygo 1.0): .RowSpan is an attribute now: put s.RowSpan(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .ColumnSpan is an attribute now: put s.ColumnSpan(…) in the element's Style, given a signal or a function of the state
				tile.ColumnSpan(2).RowSpan(2)
			}
			pose := s.Transform{}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if tile.Hovered() {
				pose = s.Transform{Y: -t.Space(1), Scale: 1.02}
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			kit.Arrive(tile.AnimatePose(pose, ui.Snappy), s.Transform{Scale: 0.96}, time.Duration(i)*40*time.Millisecond).
				Children(func() { ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
		}
	})
}
