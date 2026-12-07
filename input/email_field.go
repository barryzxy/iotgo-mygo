package input

import (
	"regexp"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// EmailFieldOptions tune an EmailField.
type EmailFieldOptions struct {
	// Placeholder and Error are caller copy.
	Placeholder, Error string
}

// EmailField validates its address when focus leaves.
func EmailField(label string, value *string, o EmailFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: EmailField needs a value")
	}
	if o.Error == "" {
		o.Error = "Enter a valid email address."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	errText := ui.NewSignal[string]("")
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, in, nil)
		// Leaving the field is an event in 1.0: validating in the view body, which
		// runs once, could never catch the second blur.
		in.OnFocus(func(on bool) {
			if on {
				errText.Set("")
				return
			}
			if text := sig_value.Get(); text != "" && !emailPattern.MatchString(text) {
				errText.Set(o.Error)
			}
		})
		// the error only stands while the field holds one
		ui.Show(func() bool { return errText.Get() != "" }, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(ui.Text(errText.Get).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
	})
}
