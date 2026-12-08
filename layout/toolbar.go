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
	t := ui.Untrack(c.Theme)
	bar := ui.Toolbar(fn)
	bar.Style(s.Width(s.Fill)).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Padding(theme.InsetBar.Pad()))
	return bar
}
