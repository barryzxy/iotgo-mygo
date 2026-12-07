package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlbumCardOptions tune an AlbumCard.
type AlbumCardOptions struct {
	Play string
	// Width of the card; zero gives the default.
	Width float32
}

// AlbumCard is a cover whose play button rises.
func AlbumCard(title, artist string, art *ui.Bitmap, playing *bool, o AlbumCardOptions) ui.Element {
	c := ui.Current()
	if title == "" || playing == nil {
		panic(fmt.Sprintf("media: AlbumCard %q needs a title and state", title))
	}
	def(&o.Play, "Play")
	t := c.Theme()
	size("AlbumCard", title, &o.Width, t.Space(44))
	// TODO(mygo 1.0): .Width(o.Width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Lift(ui.Column().Style(s.Width(o.Width), s.Gap(t.Space(2))).Label(title))
	return root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
			cover(art, o.Width).Style(s.ColumnStart(1), s.RowStart(1))
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			wrap := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.End), s.JustifySelf(s.End), s.Padding(t.Space(2)))
			wrap.Children(func() {
				play := button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play})
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				play.OnChange(func() {
					root.SetChanged()
					kit.Log("AlbumCard", "toggled", "playing", *playing)
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				up := unit(root.Hovered() || play.Focused() || *playing)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 - up was left out)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				wrap.AnimatePose(s.Transform{Y: t.Space(3) * (1 - up)}, ui.Snappy)
			})
		})
		ui.Text(title).Style(s.SingleLine(true), s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
	})
}
