package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Title is bold text whose changes cross-fade.
)

func Title(text string) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .FontSize(c.Theme().Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(text).Style(s.FontWeight(s.Bold), s.FontSize(c.Theme().Rem(1.25))).ContentTransition(ui.ContentTransition{})
}
