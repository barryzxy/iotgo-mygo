package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// UnderlineFieldOptions tune an UnderlineField.
)

type UnderlineFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// UnderlineField grows an underline from its center on focus.
func UnderlineField(label string, value *string, o UnderlineFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: UnderlineField needs a value")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		box := ui.Box().Style(s.Width(s.Fill))
		box.Children(func() {
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), 0))
			wireChanged(root, in, nil)
			ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0), s.Height(1), s.Background(s.Palette.Border))
			line := ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0), s.Height(t.Space(0.5)), s.Background(s.Palette.Accent)).Style(s.Origin(0.5, 0.5))
			target := float32(0)
			if in.Focused() {
				target = 1
			}
			line.Style(s.ScaleX(ui.AnimateTo(func() float32 { return target }, ui.Snappy).Get), s.ScaleY(1))
		})
	})
}
