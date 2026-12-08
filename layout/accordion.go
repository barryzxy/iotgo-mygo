package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Accordion stacks AccordionItems inside one bordered shell.
// The caller owns exclusivity: keep one index and pass open by pointer.
func Accordion(fn func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius), s.Overflow(s.Clip))
	return root.Children(fn)
}
