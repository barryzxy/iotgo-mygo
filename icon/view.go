package icon

import "github.com/egoist/mygo/ui"

// View draws an SVG, e.g. from lucide.
func View(c *ui.Context, svg *ui.SVG) ui.Element {
	if svg == nil {
		panic("icon: View needs an SVG")
	}
	return ui.Icon(c, svg)
}
