package input

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TemplateFieldOptions 调整 TemplateField。
type TemplateFieldOptions struct {
	// Placeholder 与 Insert 是调用方给的文案。
	Placeholder, Insert string
}

// TemplateField 从菜单里插入变量词元。
func TemplateField(label string, value *string, variables []string, o TemplateFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || len(variables) == 0 {
		panic("input: TemplateField needs a value and variables")
	}
	if o.Insert == "" {
		o.Insert = "Insert variable"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextArea(sig_value).Lines(3, 8).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, nil)
		menu := ui.MenuButton(o.Insert, func(m *ui.Menu) {
			for _, variable := range variables {
				// 菜单项现在自己报告点击，
				// 不再从视图里去轮询那一下。
				m.Item(variable).OnClick(func() {
					sig_value.Set(sig_value.Peek() + "{" + variable + "}")
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("TemplateField", "inserted", "count", len(sig_value.Peek()))
				})
			}
		})
		menu.Style(s.AlignSelf(s.Start))
	})
}
