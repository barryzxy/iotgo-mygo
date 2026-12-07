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
	// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.MaxWidth(t.Space(80)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(3))).Role(ui.RoleNone)
	return root.Children(func() {
		sheen(ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9)), t.Radius)
		// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sheen(ui.Box().Style(s.Width(s.Percent(50)), s.Height(t.Space(4))), t.Space(2))
		SkeletonText(2)
	})
}
