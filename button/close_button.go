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
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))))
	root.Children(func() {
		cross := ui.Text("×")
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		cross.Style(s.Rotate(ui.AnimateTo(func() float32 { return 90 * unit(root.Hovered()) }, ui.Snappy).Get))
	})
	root.OnClick(func() {
		sound.Play(sound.Close)
	})
	return root
}
