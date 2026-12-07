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
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label("@"+name).Style(s.Padding(0, t.Space(1)), s.Radius(t.Radius), s.TextColor(s.Palette.Accent)))
	root.Background(root.AnimateColor("bg", s.Palette.Accent.Alpha(0.1+0.1*unit(root.Hovered())), ui.Snappy))
	root.Children(func() { ui.Text("@"+name).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
	if kit.Clicked(root, sound.Tap) {
		kit.Log("Mention", "opened")
	}
	return root
}
