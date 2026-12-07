package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkeletonCard is a sheen image block, title and lines.
func SkeletonCard() ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := kit.Card().FillWidth().MaxWidth(t.Space(80)).Padding(theme.InsetCard.Pad()).Gap(t.Space(3)).Role(ui.RoleNone)
	return root.Children(func() {
		sheen(ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9)), t.Radius)
		// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sheen(ui.Box().Style(s.Width(s.Percent(50)), s.Height(t.Space(4))), t.Space(2))
		SkeletonText(2)
	})
}
