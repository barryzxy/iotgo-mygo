package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnchorHeading adds a hover anchor that copies its fragment.
func AnchorHeading(text, anchor string) (root, copyAnchor ui.Element) {
	c := ui.Current()
	if anchor == "" {
		panic("typography: AnchorHeading needs an anchor")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)))
	root.Children(func() {
		Heading(text, 2)
		copyAnchor = ui.ButtonBase().Label("Copy anchor").Style(s.TextColor(s.Palette.Accent))
		target := float32(0)
		if root.Hovered() || copyAnchor.FocusVisible() {
			target = 1
		}
		kit.Press(copyAnchor).Style(ui.LiveOpacity(copyAnchor.AnimateTo("show", target, ui.Snappy))).Children(func() {
			ui.Text("#")
		})
		kit.Click(copyAnchor, sound.Pop, func() {
			c.WriteClipboard("#" + anchor)
		})
	})
	return root, copyAnchor
}
