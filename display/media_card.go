package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MediaCard is a card whose top image zooms on hover.
func MediaCard(title, body string, image *ui.Bitmap) ui.Element {
	c := ui.Current()
	if image == nil {
		panic("display: MediaCard needs an image")
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Rem(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		img := ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(t.Rem(8)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		scale := img.AnimateTo("zoom", 1+0.05*unit(root.Hovered()), ui.Snappy)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		img.Style(s.ScaleX(scale), s.ScaleY(scale))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1)), s.Padding(theme.InsetRow.Pad())).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			kit.Muted(body)
		})
	})
}
