package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// triggerInput inserts a chosen item after its trigger.
func triggerInput(label string, value *string, items []string, trigger byte, component string) ui.Element {
	c := ui.Current()
	if value == nil || len(items) == 0 {
		panic("input: " + component + " needs a value and items")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	dismissed := ui.Local(root, "dismissed", func() string { return "" })
	lastToken := ui.Local(root, "lastToken", func() string { return "" })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(value).Placeholder(label).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		changed(root, in)
		text := *value
		start := strings.LastIndexByte(text, trigger)
		query := ""
		active := start >= 0 && !strings.ContainsAny(text[start+1:], " \n")
		if active {
			query = text[start+1:]
		}
		token := ""
		if active {
			token = text[start:]
		}
		if token != *lastToken {
			*dismissed = ""
			*lastToken = token
		}
		var matches []string
		if active {
			for _, item := range items {
				if query == "" || strings.Contains(strings.ToLower(item), strings.ToLower(query)) {
					matches = append(matches, item)
				}
			}
		}
		if active && len(matches) > 0 && *dismissed != token {
			*open = true
		} else if !active {
			*open = false
			*dismissed = ""
			*lastToken = ""
		}
		panel := ui.Popover(in, open, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
				for i, item := range matches {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					row := ui.Button(item).Style(s.Width(s.Fill), s.Justify(s.Start))
					if kit.Clicked(row, sound.Select) {
						*value = text[:start] + string(trigger) + item + " "
						*open = false
						*dismissed = token
						root.SetChanged()
						kit.Log(component, "selected", "index", i)
					}
				}
			})
		})
		if panel.Dismissed() {
			*open = false
			*dismissed = token
		}
	})
}

// MentionInput opens @ suggestions and inserts a mention.
func MentionInput(label string, value *string, people []string) ui.Element {
	return triggerInput(label, value, people, '@', "MentionInput")
}
