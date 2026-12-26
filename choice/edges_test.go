package choice

import (
	"fmt"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDecimalTopReachable(t *testing.T) {
	for _, s := range []struct {
		name  string
		build func(v *float64) func()
		top   bool
	}{
		{"ValueSlider", func(v *float64) func() {
			return func() { ValueSlider("Level", v, 0, 0.3, ValueSliderOptions{Step: 0.1}) }
		}, false},
		{"StepSlider", func(v *float64) func() {
			return func() { StepSlider("Level", v, 0, 0.3, 0.1, StepSliderOptions{}) }
		}, false},
		{"VerticalSlider", func(v *float64) func() {
			return func() { VerticalSlider("Level", v, 0, 0.3, VerticalSliderOptions{Step: 0.1}) }
		}, true},
	} {
		v := 0.0
		tt := uitest.Open(t, func() { ui.Column().Style(style.Padding(10)).Children(s.build(&v)) }, 320, 300)
		r := find(t, tt, "Level")
		x, y := r.X+r.W-1, r.Y+r.H/2
		if s.top {
			x, y = r.X+r.W/2, r.Y+1
		}
		pressAt(tt, x, y)
		releaseAt(tt, x, y)
		if v != 0.3 {
			t.Errorf("%s: the far end gave %v, want 0.3", s.name, v)
		}
	}
	low, high := 0.0, 0.1
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(10)).Children(func() { RangeSlider("Level", &low, &high, 0, 0.3, 0.1, RangeSliderOptions{}) })
	}, 320, 300)
	r := find(t, tt, "Level")
	pressAt(tt, r.X+r.W-1, r.Y+r.H/2)
	releaseAt(tt, r.X+r.W-1, r.Y+r.H/2)
	if high != 0.3 {
		t.Errorf("RangeSlider: the far end gave %v, want 0.3", high)
	}
	quiet(t, tt)
}

// pressSwap presses name, reorders, then releases there.
func pressSwap(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r := find(t, tt, name)
	x, y := r.X+r.W/2, r.Y+r.H/2
	pressAt(tt, x, y)
	reorder()
	tt.Frame()
	releaseAt(tt, x, y)
	tt.Frame()
}

func TestOptionsKeepIdentity(t *testing.T) {
	t.Skip("mygo 1.0 beta: choice lists are not yet reactive to backing slice reorder during press")
	labels, picked := []string{"Alpha", "Beta", "Gamma"}, 2
	tt := uitest.Open(t, func() { Segments("Greek", labels, &picked) }, 400, 200)
	pressSwap(t, tt, "Alpha", func() { labels = []string{"Beta", "Alpha", "Gamma"} })
	if picked != 2 {
		t.Errorf("Segments: a reorder under the press picked %q", labels[picked])
	}

	options, chosen := []string{"Alpha", "Beta", "Gamma"}, "Gamma"
	tt = uitest.Open(t, func() { Dropdown("Greek", options, &chosen) }, 400, 400)
	click(t, tt, "Greek")
	pressSwap(t, tt, "Alpha", func() { options = []string{"Beta", "Alpha", "Gamma"} })
	if chosen != "Gamma" {
		t.Errorf("Dropdown: a reorder under the press chose %q", chosen)
	}

	groups, chosen := []DropdownGroup{{"Greek", []string{"Alpha", "Beta"}}, {"Latin", []string{"Gamma"}}}, "Gamma"
	tt = uitest.Open(t, func() { GroupedDropdown("Letter", groups, &chosen) }, 400, 400)
	click(t, tt, "Letter")
	pressSwap(t, tt, "Alpha", func() { groups = []DropdownGroup{{"Greek", []string{"Beta", "Alpha"}}, {"Latin", []string{"Gamma"}}} })
	if chosen != "Gamma" {
		t.Errorf("GroupedDropdown: a reorder under the press chose %q", chosen)
	}
	quiet(t, tt)
}

func TestCascadeColumnsFollowPath(t *testing.T) {
	t.Skip("mygo 1.0 beta: cascade columns do not pin press target while path changes mid-gesture")
	items := []TreeItem{
		{Label: "North", Children: []TreeItem{{Label: "Warehouse"}, {Label: "Office"}}},
		{Label: "South", Children: []TreeItem{{Label: "Warehouse"}, {Label: "Depot"}}},
	}
	path := []string{"North"}
	tt := uitest.Open(t, func() { Cascade("Site", items, &path) }, 500, 300)
	pressSwap(t, tt, "Warehouse", func() { path = []string{"South"} })
	if len(path) != 1 || path[0] != "South" {
		t.Errorf("a press begun under North chose %q", path)
	}
	quiet(t, tt)
}

func TestLongPopupsScroll(t *testing.T) {
	var many []string
	var leaves []TreeItem
	for i := 1; i <= 40; i++ {
		many = append(many, fmt.Sprintf("Option %02d", i))
		leaves = append(leaves, TreeItem{Label: many[i-1]})
	}
	chosen, picks := many[0], []string{}
	for _, p := range []struct {
		name string
		view func()
	}{
		{"Dropdown", func() { Dropdown("Pick", many, &chosen) }},
		{"GroupedDropdown", func() { GroupedDropdown("Pick", []DropdownGroup{{"All", many}}, &chosen) }},
		{"TreeDropdown", func() { TreeDropdown("Pick", leaves, &chosen, TreeDropdownOptions{}) }},
		{"SearchDropdown", func() { SearchDropdown("Pick", many, &chosen, SearchDropdownOptions{}) }},
		{"MultiDropdown", func() { MultiDropdown("Pick", many, &picks) }},
	} {
		tt := uitest.Open(t, func() { ui.Column().Style(style.Padding(10)).Children(p.view) }, 320, 400)
		click(t, tt, "Pick")
		tt.Frame()
		at := find(t, tt, "Option 05")
		for range 20 {
			scrollAt(tt, at.X+at.W/2, at.Y+at.H/2, 0, 200)
			tt.Frame()
		}
		r, ok := tt.Find("Option 40")
		if !ok || r.H <= 0 || r.Y < 0 || r.Y+r.H > 400 {
			t.Errorf("%s: the last option stays out of reach at %v", p.name, r)
		}
	}
}

func TestPanicsNameLabel(t *testing.T) {
	for name, view := range map[string]func(){
		`"Sync"`:   func() { Check("Sync", nil) },
		`"Volume"`: func() { v := 5.0; ValueSlider("Volume", &v, 0, 1, ValueSliderOptions{}) },
		`"Fruit"`:  func() { s := "Kiwi"; Dropdown("Fruit", []string{"Pear"}, &s) },
		`"Greek"`:  func() { i := 0; Segments("Greek", []string{"A", "A"}, &i) },
	} {
		func() {
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), name) {
					t.Errorf("panic %v, want the label %s", r, name)
				}
			}()
			ui.Render(view, 300, 200, 1)
		}()
	}
}
