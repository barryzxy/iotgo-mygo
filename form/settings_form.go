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
	Control func() ui.Element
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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(6)))
	return root.Children(func() {
		for _, g := range groups {
			layout.Section(g.Title, func() {
				for _, s := range g.Settings {
					settingRow(s)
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

// settingRow draws one setting; its control reports each change it takes.
func settingRow(s Setting) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// A 1.0 view is made once, so a row learns of an edit in the
	// handler the control runs, not by asking the element afterwards.
	report := func() {
		switch {
		case s.On != nil:
			kit.Log("SettingsForm", "toggled", "setting", s.Title, "on", *s.On)
		case s.Control != nil:
			kit.Log("SettingsForm", "edited", "setting", s.Title)
		default:
			kit.Log("SettingsForm", "selected", "setting", s.Title)
		}
	}
	if s.On != nil {
		choice.ToggleRow(s.Title, s.Description, s.On).OnChange(report)
		return
	}
	text := func() {
		col := ui.Column().Style(style.Gap(t.Space(0.5)))
		if s.Stacked {
			// Stacked rows give the text the whole line; beside a control the column
			// only takes what is left over.
			col = col.Style(style.Width(style.Fill))
		} else {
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
			// A button reports a press, a field an edit: the slot takes either.
			field.OnClick(report)
			field.OnChange(report)
			return
		}
		choice.Dropdown(s.Title, s.Choices, s.Choice).OnChange(report)
	}
	if s.Stacked {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(2))).Children(draw)
	} else {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(draw)
	}
}
