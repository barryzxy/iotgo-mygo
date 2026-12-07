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
	t := c.Theme()
	size("Polaroids", label, &o.Size, t.Space(40))
	tilts := [...]float32{-7, 5, -3, 8, -5, 3}
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Padding(t.Space(6))).Label(label)
	return root.Children(func() {
		top := len(images) - 1
		for i, img := range images {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Shadow(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			card := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.JustifySelf(s.Center), s.AlignSelf(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(2), t.Space(5), t.Space(2)), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(1), Blur: t.Space(3), Spread: 0, Color: kit.Shade(0.12)}))
			pose := s.Transform{Rotate: tilts[i%len(tilts)]}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if i == top && card.Hovered() {
				pose = s.Transform{Y: -t.Space(3), Scale: 1.04}
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			kit.Arrive(card.AnimatePose(pose, ui.Bouncy), s.Transform{Y: t.Space(4)}, time.Duration(i)*60*time.Millisecond).
				Children(func() {
					ui.Image(img).Fit(ui.Cover).Size(o.Size, o.Size)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(captions[i]).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
				})
		}
	})
}
