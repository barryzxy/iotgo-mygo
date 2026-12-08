package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Address is the value an AddressField edits.
type Address struct{ Street, City, Region, Postal string }

// AddressFieldOptions tune an AddressField.
type AddressFieldOptions struct {
	// Street, City, Region and Postal are row labels.
	Street, City, Region, Postal string
}

// AddressField edits street, city, region and postal code.
func AddressField(value *Address, o AddressFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: AddressField needs a value")
	}
	if o.Street == "" {
		o.Street = "Street"
	}
	if o.City == "" {
		o.City = "City"
	}
	if o.Region == "" {
		o.Region = "Region"
	}
	if o.Postal == "" {
		o.Postal = "Postal code"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	rows := []struct {
		label string
		value *string
	}{{o.Street, &value.Street}, {o.City, &value.City}, {o.Region, &value.Region}, {o.Postal, &value.Postal}}
	return root.Children(func() {
		for i, row := range rows {
			line := ui.Row().Key(i).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
			kit.Arrive(line, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				kit.Muted(row.label).Style(s.Width(t.Rem(6)))
				in := ui.TextInput(ptrString(row.value)).Placeholder(row.label).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
					Background), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border))
				wireChanged(root, in, nil)
			})
		}
	})
}
