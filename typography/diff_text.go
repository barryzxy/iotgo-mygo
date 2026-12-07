package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// DiffText shows deleted and inserted text with changing fades.
)

func DiffText(deleted, inserted string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Children(func() {
		ui.Text(deleted).Style(s.MinWidth(1), s.MinHeight(t.FontSize), s.TextColor(s.Palette.Danger), s.Strikethrough(true)).
			ContentTransition(ui.ContentTransition{})
		ui.Text(inserted).Style(s.MinWidth(1), s.MinHeight(t.FontSize), s.TextColor(s.Palette.Success)).
			ContentTransition(ui.ContentTransition{})
	})
}
