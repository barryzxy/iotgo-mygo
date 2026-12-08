package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Inset is a recessed surface whose color follows the theme.
func Inset(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	e := ui.Column().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius))
	// A palette token is resolved as it paints, which is what makes it follow
	// the theme on its own: tweening towards it would read no signal at all,
	// and a token blended by an animation goes to black.
	return e.Style(s.Background(s.Palette.Surface)).Children(content)
}
