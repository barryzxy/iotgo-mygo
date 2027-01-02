package input

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnitFieldOptions 调整 UnitField。
type UnitFieldOptions struct {
	// Min、Max 与 Step 限制这个数字。
	Min, Max, Step float64
}

// UnitField 把一个数字与一个单位下拉配成一对。
func UnitField(label string, value *float64, unit *string, units []string, o UnitFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) || unit == nil || !slices.Contains(units, *unit) {
		panic("input: UnitField needs a finite value and selected unit")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if o.Max == 0 {
		o.Max = 1000000
	}
	if len(units) == 0 || !finite(o.Min) || !finite(o.Max) || !finite(o.Step) || o.Step <= 0 || o.Min > o.Max {
		panic("input: UnitField needs units and a valid range")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	unitSig := ptrString(unit)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
			sig_value := ptrFloat64(value)
			in := ui.NumberInput(sig_value, o.Min, o.Max, o.Step).Style(s.Grow(1), s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			// 同上 CurrencyField：beta.16 起数字框回 typed element，递进去前取内嵌的 Element。
			wireChanged(root, in.Element, nil)
			menu := ui.MenuButton("", func(m *ui.Menu) {
				for _, choice := range units {
					// 菜单是打开时重建的，所以那下勾选可以直接比对宿主的值；
					// 而选中这件事本身则去动那支信号。
					m.Item(choice).Checked(*unit == choice).OnClick(func() {
						unitSig.Set(choice)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("UnitField", "unit")
					})
				}
			})
			menu.Children(func() {
				// 按钮要说的是当前哪个单位在生效，所以它的文字跟着选择走。
				ui.Dynamic(func() {
					ui.Text(unitSig.Get()).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
}
