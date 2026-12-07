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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	wasFocused := ui.Local(root, "focused", func() bool { return false })
	errText := ui.Local(root, "error", func() string { return "" })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Scheme).Style(s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
			changed(root, in)
			if in.Focused() {
				*errText = ""
			} else if *wasFocused && *value != "" {
				u, err := url.Parse(o.Scheme + *value)
				if err != nil || u.Hostname() == "" {
					*errText = o.Error
				}
			}
			*wasFocused = in.Focused()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *errText != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(*errText).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		}
	})
}
