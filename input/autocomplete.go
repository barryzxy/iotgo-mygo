package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Autocomplete is a text input with filtering styled suggestions.
func Autocomplete(label string, value *string, suggestions []string) ui.Element {
	c := ui.Current()
	if value == nil || len(suggestions) == 0 {
		panic("input: Autocomplete needs a value and suggestions")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	dismissed := ui.Local(root, "dismissed", func() string { return "" })
	lastQuery := ui.Local(root, "lastQuery", func() string { return *value })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(value).Placeholder(label).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		changed(root, in)
		var matches []string
		for _, item := range suggestions {
			if strings.Contains(strings.ToLower(item), strings.ToLower(*value)) {
				matches = append(matches, item)
			}
		}
		if *value != *lastQuery {
			*dismissed = ""
			*lastQuery = *value
		}
		if in.Focused() && len(matches) > 0 && *dismissed != *value {
			*open = true
		}
		panel := ui.Popover(in, open, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
				for i, item := range matches {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					row := ui.Button(item).Style(s.Width(s.Fill), s.Justify(s.Start))
					if kit.Clicked(row, sound.Select) {
						*value = item
						*lastQuery = item
						*open = false
						*dismissed = item
						root.SetChanged()
						kit.Log("Autocomplete", "selected", "index", i)
					}
				}
			})
		})
		if panel.Dismissed() {
			*open = false
			*dismissed = *value
		}
	})
}
