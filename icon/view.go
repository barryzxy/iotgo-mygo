package icon

import "github.com/egoist/mygo/ui"

// View draws an SVG the caller already holds, e.g. a brand mark.
func View(c *ui.Context, svg *ui.SVG) ui.Element {
	if svg == nil {
		panic("icon: View needs an svg")
	}
	return ui.Icon(c, svg)
}
