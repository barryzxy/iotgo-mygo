package input

import (
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Combobox is a styled combobox with a scaling popup.
func Combobox(label string, selected *string, options []string) ui.Element {
	c := ui.Current()
	if selected == nil || !slices.Contains(options, *selected) {
		panic("input: Combobox needs a selected option")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	text := ui.Local(root, "text", func() string { return *selected })
	return root.Children(func() {
		combo := ui.ComboboxBase(text).Key("combo")
		combo.Input.FillWidth().Label(label).Placeholder(label).Style(s.Padding(t.Space(2), t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		if !combo.Input.Focused() && *text != *selected {
			*text = *selected
		}
		combo.Popup(func(panel ui.Element) {
			panel.Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.96}, 0)
			shown := options
			if combo.Filtering() {
				shown = matchingOptions(options, *text)
			}
			for _, option := range shown {
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				item := combo.Item(option).Style(s.Padding(t.Space(2), t.Space(3))).Style(s.Radius(t.Radius - t.Space(0.5)))
				if item.Highlighted() {
					item.Background(s.Palette.Accent).TextColor(s.Palette.AccentText)
				}
				item.Children(func() { ui.Text(option) })
			}
		})
		// TODO(mygo 1.0): .Chosen is not in 1.0: see docs/ui/migration.md
		if chosen, ok := combo.Chosen(); ok {
			*selected = chosen
			*text = chosen
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("Combobox", "selected", "index", slices.Index(options, chosen))
		}
	})
}

// matchingOptions filters options, prefix matches first.
func matchingOptions(options []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return options
	}
	var starts, contains []string
	for _, option := range options {
		lower := strings.ToLower(option)
		if strings.HasPrefix(lower, q) {
			starts = append(starts, option)
		} else if strings.Contains(lower, q) {
			contains = append(contains, option)
		}
	}
	return append(starts, contains...)
}
