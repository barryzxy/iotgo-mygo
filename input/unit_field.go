package input

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnitFieldOptions tune a UnitField.
type UnitFieldOptions struct {
	// Min, Max and Step bound the number.
	Min, Max, Step float64
}

// UnitField pairs a number with a unit select.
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
			wireChanged(root, in, nil)
			menu := ui.MenuButton("", func(m *ui.Menu) {
				for _, choice := range units {
					// A menu is rebuilt as it opens, so the tick can compare the
					// host value directly; the pick itself moves the signal.
					m.Item(choice).Checked(*unit == choice).OnClick(func() {
						unitSig.Set(choice)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("UnitField", "unit")
					})
				}
			})
			menu.Children(func() {
				// The button says which unit is on, so its text follows the pick.
				ui.Dynamic(func() {
					ui.Text(unitSig.Get()).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
}
