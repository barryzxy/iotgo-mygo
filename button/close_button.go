package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CloseButton turns its cross ninety degrees on hover.
func CloseButton(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("button: CloseButton needs a label")
	}
	t := ui.Untrack(c.Theme)
	root := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))))
	root.Children(func() {
		ui.Text("×").Style(
			s.Rotate(0),
			s.Hover(s.Rotate(90)),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}),
		)
	})
	root.OnClick(func() {
		sound.Play(sound.Close)
	})
	return root
}
