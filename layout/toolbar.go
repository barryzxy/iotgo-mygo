package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Toolbar is the design system's action row for the controls fn builds, the styled
// sibling of ui.Toolbar. It keeps everything the kernel gives a toolbar — the
// overflow menu that folds controls that no longer fit into a trailing chevron,
// the horizontal focus group (Left, Right, Home, End), and the toolbar role for
// assistive technology — and wears the bar face so it lines up with Bar: buttons,
// toggles and menu buttons inside take no face until hovered. A chain .Label names
// it for assistive technology, as ui.Toolbar expects.
func Toolbar(c *ui.Context, fn func()) ui.Element {
	t := c.Theme()
	bar := ui.Toolbar(c, fn)
	bar.FillWidth().Radius(t.Radius).Background(t.Surface).Border(1, t.Border).
		Padding(theme.InsetBar.Pad(c))
	return bar
}
