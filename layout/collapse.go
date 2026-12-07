package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Collapse shows content while open; its height springs.
)

func Collapse(open bool, content func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), ui.Animate(&ui.Transition{Animation: collapseSpring, Size: true})).Children(func() {
		if open {
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Column().Key("body").Style(s.Width(s.Fill)).Transition(collapseMotion).Children(content)
		}
	})
}
