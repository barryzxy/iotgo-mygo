package form

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestAdvancedSearch(t *testing.T) {
	var rules []Rule
	searched := 0
	before := baseline()
	tt := ui.NewTester(func() {
		// The search button is the caller's to wire, cue and all.
		_, search := AdvancedSearch([]string{"Title", "Author"}, &rules, AdvancedSearchOptions{})
		kit.Click(search, sound.Tap, func() { searched++ })
	}, 700, 400)
	click(t, tt, "Search")
	click(t, tt, "Add rule")
	typeInto(t, tt, "Value", "go")
	click(t, tt, "Add rule")
	settles(t, tt, "AdvancedSearch add")
	if len(rules) != 2 || rules[0] != (Rule{"Title", "contains", "go"}) {
		t.Fatalf("rules %+v", rules)
	}
	click(t, tt, "Remove rule")
	settles(t, tt, "AdvancedSearch remove")
	if len(rules) != 1 || rules[0].Value != "" {
		t.Fatalf("after removing the first: %+v", rules)
	}
	click(t, tt, "Search")
	if searched != 1 {
		t.Errorf("searched %d", searched)
	}
	cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap)
	panics(t, "no fields", func() { render(func() { AdvancedSearch(nil, &rules, AdvancedSearchOptions{}) }) })
}

func TestFilterPanel(t *testing.T) {
	var picked []Filter
	facets := []Facet{{"Color", []string{"Red", "Blue"}, []int{3, 5}}, {"Size", []string{"S"}, []int{2}}}
	before := baseline()
	tt := ui.NewTester(func() { FilterPanel(facets, &picked, FilterPanelOptions{}) }, 400, 400)
	find(t, tt, "5")
	if tt.HasText("Clear filters") {
		t.Error("clear shown with nothing picked")
	}
	click(t, tt, "Red")
	click(t, tt, "S")
	if len(picked) != 2 || picked[0] != (Filter{"Color", "Red"}) {
		t.Fatalf("picked %+v", picked)
	}
	click(t, tt, "Red")
	if len(picked) != 1 || picked[0] != (Filter{"Size", "S"}) {
		t.Fatalf("after unpicking: %+v", picked)
	}
	click(t, tt, "Clear filters")
	settles(t, tt, "FilterPanel")
	if len(picked) != 0 || tt.HasText("Clear filters") {
		t.Errorf("picked %+v after clear", picked)
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Tap)
	panics(t, "counts", func() {
		render(func() { FilterPanel([]Facet{{"A", []string{"x"}, nil}}, &picked, FilterPanelOptions{}) })
	})
}

func TestSettingsForm(t *testing.T) {
	sound, theme := false, "Light"
	tt := ui.NewTester(func() {
		SettingsForm([]SettingGroup{{"General", []Setting{
			{Title: "Sounds", Description: "Play cues", On: &sound},
			{Title: "Theme", Choice: &theme, Choices: []string{"Light", "Dark"}},
		}}})
	}, 500, 300)
	find(t, tt, "General")
	click(t, tt, "Sounds")
	if !sound {
		t.Errorf("sound %v", sound)
	}
	panics(t, "both kinds", func() {
		render(func() {
			SettingsForm([]SettingGroup{{"G", []Setting{{Title: "X", On: &sound, Choice: &theme}}}})
		})
	})
}

func TestProfileForm(t *testing.T) {
	var v Profile
	before := baseline()
	tt := ui.NewTester(func() {
		ProfileForm(&v, ProfileFormOptions{})
	}, 500, 600)
	click(t, tt, "Save profile")
	click(t, tt, "Add link")
	typeInto(t, tt, "Link", "https://example.com")
	typeInto(t, tt, "Name", "Ada")
	click(t, tt, "Save profile")
	if v.Name != "Ada" || len(v.Links) != 1 || v.Links[0] != "https://example.com" {
		t.Fatalf("value %+v", v)
	}
	click(t, tt, "Remove link")
	settles(t, tt, "ProfileForm")
	if len(v.Links) != 0 {
		t.Errorf("links %q", v.Links)
	}
	cues(t, before, sound.Tap, sound.Success, sound.Tap)
}

func TestAddressForm(t *testing.T) {
	var addr input.Address
	country := "Canada"
	tt := ui.NewTester(func() {
		AddressForm(&addr, &country, []string{"Canada", "Japan"}, AddressFormOptions{})
	}, 500, 400)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Type("1 Main St")
	tt.Frame()
	if addr.Street != "1 Main St" {
		t.Errorf("street %q", addr.Street)
	}
	bad := "Mars"
	panics(t, "unknown country", func() {
		render(func() { AddressForm(&addr, &bad, []string{"Canada"}, AddressFormOptions{}) })
	})
}

func TestShippingForm(t *testing.T) {
	var v Shipping
	before := baseline()
	tt := ui.NewTester(func() {
		ShippingForm(&v, []Speed{{"Standard", "Free, 5 days"}, {"Express", "$9, 1 day"}}, ShippingFormOptions{})
	}, 500, 600)
	click(t, tt, "Express")
	if v.Speed != "Express" {
		t.Errorf("speed %q", v.Speed)
	}
	cues(t, before, sound.Select)
	panics(t, "no speeds", func() { render(func() { ShippingForm(&v, nil, ShippingFormOptions{}) }) })
}

func TestAdvancedSearchEmptyOperators(t *testing.T) {
	var rules []Rule
	tt := ui.NewTester(func() {
		AdvancedSearch([]string{"Title"}, &rules, AdvancedSearchOptions{Operators: []string{}})
	}, 700, 300)
	click(t, tt, "Add rule")
	if len(rules) != 1 || rules[0].Op != "contains" {
		t.Errorf("rules %+v", rules)
	}
}
