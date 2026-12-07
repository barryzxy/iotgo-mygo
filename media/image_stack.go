package media

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageStackOptions tune an ImageStack.
type ImageStackOptions struct {
	// Size is a card's width; zero gives the default.
	Size float32
}

// ImageStack fans images; a click brings the next forward.
func ImageStack(label string, images []*ui.Bitmap, top *int, o ImageStackOptions) ui.Element {
	c := ui.Current()
	pictures("ImageStack", label, images)
	chosen("ImageStack", label, top, 0, len(images))
	t := c.Theme()
	size("ImageStack", label, &o.Size, t.Space(40))
	n, sz := len(images), o.Size
	// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(8), t.Space(14)), s.Align(s.Center), s.Justify(s.Center)))
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	root.OnClick(func() {
		if n > 1 {
			*top = (*top + 1) % n
			root.SetChanged()
			sound.Play(sound.Swipe)
			kit.Log("ImageStack", "cycled", "index", *top)
		}
	})
	shown := *top
	return root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
			for k := n - 1; k >= 0; k-- {
				i := (shown + k) % n
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				side, fan := float32(1), float32((k+1)/2)
				if k%2 == 1 {
					side = -1
				}
				// TODO(mygo 1.0): .Shadow(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				card := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.
					Surface), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(1), Blur: t.Space(3), Spread: 0, Color: kit.Shade(0.12)})).Style(s.Width(sz), s.Height(sz*0.75))

				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				card.AnimatePose(s.Transform{Rotate: side * fan * 6, X: side * fan * t.Space(5), Scale: 1 - float32(k)*0.04}, ui.Snappy).
					Children(func() { ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
			}
		})
	})
}
