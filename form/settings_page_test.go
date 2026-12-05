package form

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// book returns two categories with copy rows.
func book() []SettingsCategory {
	return []SettingsCategory{
		{ID: "general", Title: "General", Icon: "settings", Sections: []SettingsSection{
			{ID: "look", Title: "Appearance", Items: []SettingsItem{
				{ID: "dark", Title: "Dark mode", Description: "Dim the whole app"},
			}},
		}},
		{ID: "serial", Title: "Serial", Icon: "wrench", Sections: []SettingsSection{
			{ID: "link", Items: []SettingsItem{
				{ID: "baud", Title: "Baud rate", Build: func(c *ui.Context) { ui.Text(c, "9600") }},
				{ID: "probe", Title: "Ports", Build: func(c *ui.Context) { ui.Text(c, "COM3") }},
			}},
		}},
	}
}

func TestSettingsPageRail(t *testing.T) {
	category, changed := "", 0
	tt := ui.NewTester(func(c *ui.Context) {
		root, _ := SettingsPage(c, &category, book(), SettingsPageOptions{})
		if root.Changed() {
			changed++
		}
	}, 700, 500)
	settles(t, tt, "SettingsPage")
	if category != "general" {
		t.Fatalf("empty selection landed on %q", category)
	}
	find(t, tt, "Dark mode")
	before := baseline()
	click(t, tt, "Serial")
	if category != "serial" || changed != 1 {
		t.Fatalf("rail: category %q, changed %d", category, changed)
	}
	find(t, tt, "Baud rate")
	cues(t, before, sound.Select)
	panics(t, "unknown category", func() {
		render(func(c *ui.Context) { id := "nope"; SettingsPage(c, &id, book(), SettingsPageOptions{}) })
	})
	panics(t, "no categories", func() {
		render(func(c *ui.Context) { id := ""; SettingsPage(c, &id, nil, SettingsPageOptions{}) })
	})
}

func TestSettingsPageSearch(t *testing.T) {
	category := "general"
	tt := ui.NewTester(func(c *ui.Context) {
		SettingsPage(c, &category, book(), SettingsPageOptions{})
	}, 700, 500)
	settles(t, tt, "SettingsPage search")
	tt.Key(0, ui.KeyTab)
	tt.Type("rate")
	tt.Frame()
	find(t, tt, "Results")
	find(t, tt, "Baud rate")
	if tt.HasText("Dark mode") {
		t.Errorf("search kept unmatched rows: %q", tt.Texts())
	}
	click(t, tt, "Clear search")
	settles(t, tt, "search cleared")
	if !tt.HasText("Dark mode") || tt.HasText("Results") {
		t.Errorf("clear left %q", tt.Texts())
	}
	if category != "general" {
		t.Errorf("search moved the category to %q", category)
	}

	quiet := ui.NewTester(func(c *ui.Context) {
		id := "general"
		SettingsPage(c, &id, book(), SettingsPageOptions{})
	}, 700, 500)
	settles(t, quiet, "empty search")
	quiet.Key(0, ui.KeyTab)
	quiet.Type("zzz")
	quiet.Frame()
	find(t, quiet, "No settings match that search.")
}

func TestSettingControl(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if SettingsForm(c, []SettingGroup{{"Link", []Setting{
			{Title: "Ports", Description: "List them", Control: func(cc *ui.Context) ui.Element {
				b := kit.Press(ui.ButtonBase(cc).Label("Reload"))
				return b.Children(func() { ui.Text(cc, "Reload") })
			}},
		}}}).Changed() {
			changed++
		}
	}, 500, 300)
	settles(t, tt, "SettingsForm control")
	click(t, tt, "Reload")
	if changed != 1 {
		t.Errorf("the control slot changed the form %d times", changed)
	}
	panics(t, "control drew nothing", func() {
		render(func(c *ui.Context) {
			SettingsForm(c, []SettingGroup{{"G", []Setting{
				{Title: "X", Control: func(cc *ui.Context) ui.Element { return ui.Element{} }},
			}}})
		})
	})
	panics(t, "control beside a switch", func() {
		on := true
		render(func(c *ui.Context) {
			SettingsForm(c, []SettingGroup{{"G", []Setting{
				{Title: "X", On: &on, Control: func(cc *ui.Context) ui.Element { return ui.Box(cc) }},
			}}})
		})
	})
}
