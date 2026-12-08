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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)))
			wireChanged(root, in, nil)
			// the clear button only stands while there is text to clear
			ui.Show(func() bool { return sig_value.Get() != "" }, func() {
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
