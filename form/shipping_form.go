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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4)))
	return root.Children(func() {
		edited(root, input.AddressField(&value.Address, o.Address))
		ui.Text(o.Delivery).Style(style.FontWeight(600))
		for _, s := range speeds {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			choice.OptionCard(s.Name, s.Detail, s.Name, &value.Speed).OnChange(func() {
				root.SetChanged()
				kit.Log("ShippingForm", "speed")
			})
		}
	})
}
