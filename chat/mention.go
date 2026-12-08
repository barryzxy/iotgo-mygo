package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mention is a highlighted "@name" in text.
func Mention(name string) ui.Element {
	c := ui.Current()
	if name == "" {
		panic("chat: Mention needs a name")
	}
	t := ui.Untrack(c.Theme)
	root := kit.Press(ui.ButtonBase().Label("@"+name).Style(s.Padding(0, t.Space(1)), s.Radius(t.Radius), s.TextColor(s.Palette.Accent)))
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.1 + 0.1*unit(rootHot.Get())) }, ui.Snappy).Get))
	root.Children(func() { ui.Text("@"+name).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
	kit.Click(root, sound.Tap, func() {
		kit.Log("Mention", "opened")
	})
	return root
}
