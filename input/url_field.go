package input

import (
	"net/url"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// URLFieldOptions tune a URLField.
type URLFieldOptions struct {
	// Scheme, Placeholder and Error are caller copy.
	Scheme, Placeholder, Error string
}

// URLField keeps a scheme and validates hosts on blur.
func URLField(label string, value *string, o URLFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: URLField needs a value")
	}
	if o.Scheme == "" {
		o.Scheme = "https://"
	}
	if o.Error == "" {
		o.Error = "Enter a valid URL host."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	errText := ui.NewSignal[string]("")
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Scheme).Style(s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
			wireChanged(root, in, nil)
			// Leaving the field is an event in 1.0: validating in the view body,
			// which runs once, could never catch the second blur.
			in.OnFocus(func(on bool) {
				if on {
					errText.Set("")
					return
				}
				text := sig_value.Get()
				if text == "" {
					return
				}
				if u, err := url.Parse(o.Scheme + text); err != nil || u.Hostname() == "" {
					errText.Set(o.Error)
				}
			})
		})
		// the error only stands while the field holds one
		ui.Show(func() bool { return errText.Get() != "" }, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(ui.Text(errText.Get).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
	})
}
