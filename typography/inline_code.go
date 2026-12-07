package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// InlineCode is monospace text on a surface pill.
)

func InlineCode(text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(text).Style(s.AlignSelf(s.Start), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Padding(t.Space(0.5), t.Space(1)), s.Radius(999), s.Background(s.Palette.
		Surface)).ContentTransition(ui.ContentTransition{})
}
