package input

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputGroup 把几个输入框与一个动作按钮拼成共享边框的一行。
func InputGroup(labels []string, values []*string, actionLabel string) (root, action ui.Element) {
	c := ui.Current()
	if len(labels) == 0 || len(labels) != len(values) || actionLabel == "" {
		panic("input: InputGroup needs one value per label and an action")
	}
	for _, value := range values {
		if value == nil {
			panic("input: InputGroup needs every value")
		}
	}
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.Width(s.Fill))
	root.Children(func() {
		for i := range labels {
			field := ui.TextInputBase(ptrString(values[i]))
			field.Placeholder(labels[i])
			field.Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Background))
			field.Key(i)
			if i == 0 {
				field.Style(s.BorderWidth(1, 0, 1, 1)).Style(s.BorderColor(s.Palette.Border)).Style(s.Radius(t.Radius, 0, 0, t.Radius))
			} else {
				field.Style(s.BorderWidth(1, 0, 1, 0)).Style(s.BorderColor(s.Palette.Border)).Style(s.Radius(0))
			}
			wireChanged(root, field, nil)
		}
		action = ui.ButtonBase().Label(actionLabel).Style(s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.
			Accent), s.BorderWidth(1, 1, 1, 0), s.Radius(0, t.Radius, t.Radius, 0))
		action.Children(func() { ui.Text(actionLabel).Style(s.SingleLine(true)) })
		// 点击归应用——它自己接上返回的 action，所占的正是唯一的 OnClick 槽位，
		// 所以这一件的提示音改成跟着指针松开走。
		action.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease && ev.Button == 0 {
				sound.Play(sound.Tap)
			}
		})
	})
	return root, action
}
