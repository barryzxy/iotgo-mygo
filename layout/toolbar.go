package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toolbar is the design system's action row for the controls fn builds, the styled
// sibling of ui.Toolbar. It keeps everything the kernel gives a toolbar — the
// overflow menu that folds controls that no longer fit into a trailing chevron,
// the horizontal focus group (Left, Right, Home, End), and the toolbar role for
// assistive technology — and wears the bar face so it lines up with Bar: buttons,
// toggles and menu buttons inside take no face until hovered. A chain .Label names
// it for assistive technology, as ui.Toolbar expects.
func Toolbar(fn func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	bar := ui.Toolbar(fn)
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
	bar.FillWidth().Radius(t.Radius).Background(s.Palette.Surface).Border(1, s.Palette.Border).
		Padding(theme.InsetBar.Pad())
	return bar
}
