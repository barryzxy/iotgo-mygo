package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Setting is a switch row (On) or select row (Choice).
type Setting struct {
	Title, Description string
	On                 *bool
	Choice             *string
	Choices            []string
	// Control draws its own widget, ahead of On or Choice.
	Control func(c *ui.Context) ui.Element
	// Stacked puts Control under the text across the row's width, for a control
	// too wide to share a line with a sentence. See SettingsItem.
	Stacked bool
}

// SettingGroup is a titled list of settings.
type SettingGroup struct {
	Title    string
	Settings []Setting
}

// SettingsForm lays out grouped switch and select rows.
func SettingsForm(groups []SettingGroup) ui.Element {
	c := ui.Current()
	if len(groups) == 0 {
		panic("form: SettingsForm needs groups")
	}
	for _, g := range groups {
		for _, s := range g.Settings {
			if s.Title == "" || bound(s) != 1 {
				panic(fmt.Sprintf("form: setting %q needs a title and one control", s.Title))
			}
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(6)))
	return root.Children(func() {
		for _, g := range groups {
			layout.Section(g.Title, func() {
				for _, s := range g.Settings {
					if !settingRow(s) {
						continue
					}
					root.SetChanged()
					switch {
					case s.On != nil:
						kit.Log("SettingsForm", "toggled", "setting", s.Title, "on", *s.On)
					case s.Control != nil:
						kit.Log("SettingsForm", "edited", "setting", s.Title)
					default:
						kit.Log("SettingsForm", "selected", "setting", s.Title)
					}
				}
			})
		}
	})
}

// bound counts the controls a setting carries.
func bound(s Setting) int {
	have := 0
	if s.On != nil {
		have++
	}
	if s.Choice != nil {
		have++
	}
	if s.Control != nil {
		have++
	}
	return have
}

// settingRow draws one setting; it reports whether it changed.
func settingRow(s Setting) bool {
	c := ui.Current()
	t := c.Theme()
	if s.On != nil {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		return choice.ToggleRow(s.Title, s.Description, s.On).Changed()
	}
	edited := false
	text := func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		col := ui.Column().Style(style.Gap(t.Space(0.5)))
		if s.Stacked {
			// Stacked rows give the text the whole line; beside a control the column
			// only takes what is left over.
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
			col = col.Style(style.Width(style.Fill))
		} else {
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			col = col.Style(style.Grow(1))
		}
		col.Children(func() {
			ui.Text(s.Title).Style(style.FontWeight(500))
			if s.Description != "" {
				kit.Muted(s.Description)
			}
		})
	}
	draw := func() {
		text()
		if s.Control != nil {
			field := s.Control()
			if !field.Valid() {
				panic(fmt.Sprintf("form: setting %q control drew nothing", s.Title))
			}
			// Clicks count so buttons report through the slot.
			edited = field.Changed() || field.Clicked()
			return
		}
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		edited = choice.Dropdown(s.Title, s.Choices, s.Choice).Changed()
	}
	if s.Stacked {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(2))).Children(draw)
	} else {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(draw)
	}
	return edited
}
