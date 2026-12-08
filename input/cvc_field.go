package input

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CVCFieldOptions tune a CVCField.
type CVCFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// CVCField is three or four masked digits.
func CVCField(value *string, o CVCFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: CVCField needs a value")
	}
	if o.Label == "" {
		o.Label = "CVC"
	}
	if o.Error == "" {
		o.Error = "Use three or four digits."
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value)
		in.Placeholder(o.Label)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		in.Password(true)
		wireChanged(root, in, func() {
			digits := asciiDigits(sig_value.Get())
			if len(digits) > 4 {
				digits = digits[:4]
			}
			sig_value.Set(digits)
		})
		ui.Show(func() bool { n := len(sig_value.Get()); return n > 0 && n < 3 }, func() {
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
	})
}
