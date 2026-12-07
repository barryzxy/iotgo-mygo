package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AddressFormOptions tune an AddressForm.
type AddressFormOptions struct {
	// Country labels the select; Address labels the rows.
	Country string
	Address input.AddressFieldOptions
}

// AddressForm edits a country and a street address.
func AddressForm(value *input.Address, country *string, countries []string, o AddressFormOptions) ui.Element {
	c := ui.Current()
	if value == nil || country == nil {
		panic("form: AddressForm needs an address and a country")
	}
	def(&o.Country, "Country")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	return root.Children(func() {
		FieldGroup(o.Country, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			choice.Dropdown(o.Country, countries, country).OnChange(func() {
				root.SetChanged()
				kit.Log("AddressForm", "country")
			})
		})
		edited(root, input.AddressField(value, o.Address))
	})
}
