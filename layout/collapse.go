package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Collapse shows content while open; its height springs.
func Collapse(open func() bool, content func()) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: collapseSpring, Size: true}))
	return root.Children(func() {
		ui.Show(open, func() {
			ui.Column().Key("body").Style(s.Width(s.Fill), collapseMotion).Children(content)
		})
	})
}
