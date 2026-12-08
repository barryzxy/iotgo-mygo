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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	return root.Children(func() {
		FieldGroup(o.Country, FieldGroupOptions{}, func() {
			// 选中的国家由控件自己写回宿主指针，这里只留一声日志。
			choice.Dropdown(o.Country, countries, country).OnChange(func() {
				kit.Log("AddressForm", "country")
			})
		})
		input.AddressField(value, o.Address)
	})
}
