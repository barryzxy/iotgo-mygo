package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ribbon slides a corner label over its content.
func Ribbon(label string, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Overflow(s.Clip))
	return root.Children(func() {
		content()
		ribbon := ui.Row().Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Right(-t.Space(4)), s.Padding(t.Space(0.5), t.Space(4)), s.Background(s.Palette.
			Accent), s.TextColor(s.Palette.
			AccentText)).Style(s.Rotate(45))
		kit.Arrive(ribbon, s.Transform{X: 12}, 0).Children(func() {
			ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
		})
	})
}
