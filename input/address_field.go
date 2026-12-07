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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	rows := []struct {
		label string
		value *string
	}{{o.Street, &value.Street}, {o.City, &value.City}, {o.Region, &value.Region}, {o.Postal, &value.Postal}}
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, row := range rows {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			line := ui.Row().Key(i).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(line, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Width(t.Rem(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(row.label).Style(s.Width(t.Rem(6)))
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextInput(row.value).Placeholder(row.label).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
					Background), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border))
				changed(root, in)
			})
		}
	})
}
