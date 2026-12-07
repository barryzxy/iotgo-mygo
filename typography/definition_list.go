package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Definition pairs a term with its description.
type Definition struct{ Term, Description string }

// DefinitionList fades term and description rows in.
func DefinitionList(items []Definition) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		for i, item := range items {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Key(i).Style(s.Gap(t.Space(3)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Width(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(item.Term).Style(s.FontWeight(s.Bold), s.Width(t.Rem(10)))
				ui.Text(item.Description).Style(s.Grow(1)).ContentTransition(ui.ContentTransition{})
			})
		}
	})
}
