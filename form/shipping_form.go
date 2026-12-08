package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shipping is what a ShippingForm edits; Speed names one.
type Shipping struct {
	Address input.Address
	Speed   string
}

// Speed is a delivery option; Detail holds price and days.
type Speed struct{ Name, Detail string }

// ShippingFormOptions tune a ShippingForm.
type ShippingFormOptions struct {
	// Delivery titles the speed cards; Address labels the rows.
	Delivery string
	Address  input.AddressFieldOptions
}

// ShippingForm edits an address and picks a delivery speed card.
func ShippingForm(value *Shipping, speeds []Speed, o ShippingFormOptions) ui.Element {
	c := ui.Current()
	if value == nil || len(speeds) == 0 {
		panic("form: ShippingForm needs a value and speeds")
	}
	def(&o.Delivery, "Delivery")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4)))
	return root.Children(func() {
		input.AddressField(&value.Address, o.Address)
		ui.Text(o.Delivery).Style(style.FontWeight(600))
		for _, speed := range speeds {
			choice.OptionCard(speed.Name, speed.Detail, speed.Name, &value.Speed).OnChange(func() {
				kit.Log("ShippingForm", "speed")
			})
		}
	})
}
