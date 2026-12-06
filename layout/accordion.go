package layout

import (
	"github.com/egoist/mygo/ui"
)

// Accordion stacks AccordionItems inside one bordered shell.
// The caller owns exclusivity: keep one index and pass open by pointer.
func Accordion(c *ui.Context, fn func()) ui.Element {
	t := c.Theme()
	root := ui.Column(c).FillWidth().Border(1, t.Border).Radius(t.Radius).Clip()
	return root.Children(fn)
}
