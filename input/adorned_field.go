package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AdornedFieldOptions 调整 AdornedField。
type AdornedFieldOptions struct {
	// Placeholder 是调用方给的文案。
	Placeholder string
}

// AdornedField 有前缀与后缀两个槽位，并随焦点着色。
func AdornedField(label string, value *string, prefix, suffix func(), o AdornedFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: AdornedField needs a value")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// 焦点着色在 1.0 里是样式伪类：视图只跑一趟，而这副样子
		// 仍然跟着插入符走。
		row.Style(s.Background(s.Palette.Background), s.FocusWithin(s.Background(s.Palette.Accent.Alpha(0.08))))
		row.Style(ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
		row.Children(func() {
			if prefix != nil {
				ui.Row().Children(prefix)
			}
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), 0))
			wireChanged(root, in, nil)
			if suffix != nil {
				ui.Row().Children(suffix)
			}
		})
	})
}
