package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PolaroidsOptions tune a Polaroids.
type PolaroidsOptions struct {
	// Size of a photo; zero gives the default.
	Size float32
}

// Polaroids stacks tilted prints; the top one lifts on hover.
func Polaroids(label string, images []*ui.Bitmap, captions []string, o PolaroidsOptions) ui.Element {
	c := ui.Current()
	pictures("Polaroids", label, images)
	if len(captions) != len(images) {
		panic(fmt.Sprintf("media: Polaroids %q needs one caption per image", label))
	}
	t := ui.Untrack(c.Theme)
	size("Polaroids", label, &o.Size, t.Space(40))
	tilts := [...]float32{-7, 5, -3, 8, -5, 3}
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Padding(t.Space(6))).Label(label)
	return root.Children(func() {
		top := len(images) - 1
		for i, img := range images {
			card := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.JustifySelf(s.Center), s.AlignSelf(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(2), t.Space(5), t.Space(2)), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(1), Blur: t.Space(3), Spread: 0, Color: kit.Shade(0.12)})).Key(i)
			cardHot := kit.Hover(card)
			// 歪是固定姿势，抬升只在最上面那张、且是悬停的函数；入场交给 Arrive。
			card.Style(
				s.Rotate(tilts[i%len(tilts)]),
				s.Y(func() float32 {
					if i == top && cardHot.Get() {
						return -t.Space(3)
					}
					return 0
				}),
				s.Scale(func() float32 {
					if i == top && cardHot.Get() {
						return 1.04
					}
					return 1
				}),
			)
			kit.Arrive(card, s.Transform{Y: t.Space(4)}, time.Duration(i)*60*time.Millisecond).
				Children(func() {
					ui.Image(img).Fit(ui.Cover).Style(s.Width(o.Size), s.Height(o.Size))
					kit.Muted(captions[i]).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
				})
		}
	})
}
