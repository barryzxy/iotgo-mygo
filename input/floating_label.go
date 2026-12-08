package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// FloatingLabelOptions tune a FloatingLabel.
)

type FloatingLabelOptions struct {
	// Placeholder is used while the value is empty.
	Placeholder string
}

// FloatingLabel floats its label on focus or value.
func FloatingLabel(label string, value *string, o FloatingLabelOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: FloatingLabel needs a value")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	return root.Children(func() {
		sig_value := ptrString(value)
		focused := ui.NewSignal[bool](false)
		// the label floats while the field holds text or the focus sits inside it
		floats := ui.NewMemo(func() bool { return focused.Get() || sig_value.Get() != "" })
		floating := ui.Text(label).Style(s.Position(s.Absolute), s.Left(t.Space(3)), s.Top(0), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
		floating.Style(ui.LivePose(ui.AnimatedPose{Y: ui.AnimateTo(func() float32 {
			if floats.Get() {
				return t.Space(2)
			}
			return t.Space(4)
		}, ui.Snappy)}))
		floating.Style(s.FontSize(ui.AnimateTo(func() float32 {
			if floats.Get() {
				return t.Rem(0.85)
			}
			return t.Rem(1)
		}, ui.Snappy).Get))
		in := ui.TextInputBase(sig_value)
		in.Placeholder(o.Placeholder)
		in.Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(5), t.Space(3), t.Space(2), t.Space(3)))
		in.Label(label)
		in.OnFocus(func(on bool) { focused.Set(on) })
		wireChanged(root, in, nil)
	})
}
