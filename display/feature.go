package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature 是一格图标盒配标题与说明，会升进来。
func Feature(iconName, title, text string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Children(func() {
		IconBox(iconName, IconBoxOptions{})
		ui.Text(title).Style(s.FontWeight(s.Bold))
		kit.Muted(text)
	})
	return kit.Arrive(root, s.Transform{Y: 8}, 0)
}
