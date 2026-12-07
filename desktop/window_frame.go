package desktop

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WindowFrameOptions mark an inactive window.
type WindowFrameOptions struct{ Inactive bool }

// WindowFrame is a window with a title bar around body.
func WindowFrame(title string, o WindowFrameOptions, body func()) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(title) == "" || body == nil {
		panic(fmt.Sprintf("desktop: WindowFrame %q needs a title and a body", title))
	}
	t := c.Theme()
	root := window().Role(ui.RoleGroup).Label(title)
	if o.Inactive {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: s.Palette.Text.Alpha(0.08)}))
	}
	return root.Children(func() {
		titleBar(title, !o.Inactive, nil)
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(4))).Children(body).Key("body")
	})
}
