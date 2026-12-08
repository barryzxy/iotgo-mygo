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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		for i, img := range images {
			tile := ui.Box().Style(s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Key(i)
			tileHot := kit.Hover(tile)
			if o.Columns > 1 && i%6 == 0 {
				tile.Style(s.ColumnSpan(2), s.RowSpan(2))
			}
			// 悬停的抬升写成 pose 的函数，入场仍走 Arrive 那次过渡。
			tile.Style(
				s.Y(func() float32 {
					if tileHot.Get() {
						return -t.Space(1)
					}
					return 0
				}),
				s.Scale(func() float32 {
					if tileHot.Get() {
						return 1.02
					}
					return 1
				}),
			)
			kit.Arrive(tile, s.Transform{Scale: 0.96}, time.Duration(i)*40*time.Millisecond).
				Children(func() { ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
		}
	})
}
