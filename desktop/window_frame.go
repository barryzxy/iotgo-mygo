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
		root.Shadow(0, 2, 8, 0, s.Palette.Text.Alpha(0.08))
	}
	return root.Children(func() {
		titleBar(title, !o.Inactive, nil)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("body")
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(4))).Children(body)
	})
}
