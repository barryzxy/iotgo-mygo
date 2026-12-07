package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClearableFieldOptions tune a ClearableField.
type ClearableFieldOptions struct {
	// Placeholder and Clear label the field and action.
	Placeholder, Clear string
}

// ClearableField shows a clear button while text is present.
func ClearableField(label string, value *string, o ClearableFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: ClearableField needs a value")
	}
	if o.Clear == "" {
		o.Clear = "Clear " + label
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)))
			wireChanged(root, in, nil)
			// the clear button only stands while there is text to clear
			ui.Show(func() bool { return sig_value.Get() != "" }, func() {
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				clear := ui.ButtonBase().Key("clear").Label(o.Clear).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
				kit.Arrive(kit.Press(clear), s.Transform{Scale: 0.5}, 0).Children(func() {
					ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
				kit.Click(clear, sound.Close, func() {
					sig_value.Set("")
					root.SetChanged()
					kit.Log("ClearableField", "cleared")
				})
			})
		})
	})
}
