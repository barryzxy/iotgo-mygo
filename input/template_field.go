package input

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TemplateFieldOptions tune a TemplateField.
type TemplateFieldOptions struct {
	// Placeholder and Insert are caller copy.
	Placeholder, Insert string
}

// TemplateField inserts variable tokens from a menu.
func TemplateField(label string, value *string, variables []string, o TemplateFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || len(variables) == 0 {
		panic("input: TemplateField needs a value and variables")
	}
	if o.Insert == "" {
		o.Insert = "Insert variable"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextArea(value).Lines(3, 8).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		changed(root, in)
		menu := ui.MenuButton(o.Insert, func(m *ui.Menu) {
			for _, variable := range variables {
				if m.Item(variable).Chosen() {
					*value += "{" + variable + "}"
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("TemplateField", "inserted", "count", len(*value))
				}
			}
		})
		// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
		menu.Style(s.AlignSelf(s.Start))
	})
}
