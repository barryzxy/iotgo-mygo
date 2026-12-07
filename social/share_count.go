package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShareCountOptions: One and Label format the grouped count.
type ShareCountOptions struct{ One, Label string }

// ShareCount rolls a share count.
func ShareCount(count int, o ShareCountOptions) ui.Element {
	c := ui.Current()
	if count < 0 {
		panic("social: ShareCount must not be negative")
	}
	def(&o.One, "%s share")
	def(&o.Label, "%s shares")
	format := o.Label
	if count == 1 {
		format = o.One
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.AlignSelf(s.Start), s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(1)), s.Radius(999), s.Background(s.Palette.
		Accent.Alpha(0.08)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.9}, 0)
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
			Children(func() { glyph("share-2", 14) })
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(format, number(count))).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true))
	})
	return root
}
