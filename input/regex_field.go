package input

import (
	"fmt"
	"regexp"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RegexFieldOptions tune a RegexField.
type RegexFieldOptions struct {
	// Label, Error and Matches are caller copy.
	Label, Error, Matches string
}

// RegexField shows a match count for a pattern and sample.
func RegexField(pattern *string, sample string, o RegexFieldOptions) ui.Element {
	c := ui.Current()
	if pattern == nil {
		panic("input: RegexField needs a pattern")
	}
	if o.Label == "" {
		o.Label = "Pattern"
	}
	if o.Error == "" {
		o.Error = "Enter a valid regular expression."
	}
	if o.Matches == "" {
		o.Matches = "matches"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_pattern := ptrString(pattern)
		in := ui.TextInput(sig_pattern).Placeholder(o.Label).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, in, nil)
		// The pattern is typed, so the complaint and the count are both bindings
		// over the signal: one compile in the view body would answer once.
		bad := ui.NewMemo(func() bool {
			_, err := regexp.Compile(sig_pattern.Get())
			return err != nil
		})
		ui.Show(bad.Get, func() {
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		}, func() {
			kit.Muted(func() string {
				re, err := regexp.Compile(sig_pattern.Get())
				if err != nil {
					return ""
				}
				return fmt.Sprintf("%d %s", len(re.FindAllStringIndex(sample, -1)), o.Matches)
			}).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
		})
	})
}
