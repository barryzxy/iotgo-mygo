package data

import (
	"slices"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestCSVPreview(t *testing.T) {
	text, header := "name,age\nAda,36\nGrace,45", true
	tt := ui.NewTester(func() {
		CSVPreview("Import", &text, &header, CSVPreviewOptions{})
	}, 600, 400)
	settles(t, tt, "preview")
	if !tt.HasText("Grace") || tt.HasText("Column 1") {
		t.Fatalf("with header %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "First row is a header")
	if header || !tt.HasText("Column 1") || !tt.FrameRequested() {
		t.Fatalf("header %v, %q", header, tt.Texts())
	}
	settles(t, tt, "fade")
	cues(t, before, sound.Toggle)
	text = "a,b\nc"
	tt.Frame()
	if !tt.HasText("wrong number of fields") {
		t.Errorf("ragged rows show %q", tt.Texts())
	}
	text = ""
	tt.Frame()
	if !tt.HasText("No rows") {
		t.Errorf("empty shows %q", tt.Texts())
	}
}

func TestColumnMapper(t *testing.T) {
	mapping := []string{"", "Email"}
	tt := ui.NewTester(func() {
		ColumnMapper("Columns", []string{"full name", "mail"}, []string{"Name", "Email"}, &mapping, ColumnMapperOptions{})
	}, 600, 400)
	click(t, tt, "Map full name")
	settles(t, tt, "menu")
	before := baseline()
	click(t, tt, "Name")
	if !slices.Equal(mapping, []string{"Name", "Email"}) {
		t.Fatalf("mapping %q", mapping)
	}
	cues(t, before, sound.Select, sound.Close)
	panics(t, "unknown field", func() {
		render(func() {
			m := []string{"Phone"}
			ColumnMapper("x", []string{"a"}, []string{"Name"}, &m, ColumnMapperOptions{})
		})
	})
	panics(t, "short mapping", func() {
		render(func() {
			var m []string
			ColumnMapper("x", []string{"a"}, []string{"Name"}, &m, ColumnMapperOptions{})
		})
	})
}

func TestExportMenu(t *testing.T) {
	chosen, open := -1, false
	tt := ui.NewTester(func() {
		ExportMenu("Export", []Export{{"CSV", "a,b"}, {"JSON", `["a","b"]`}}, &chosen, &open)
	}, 500, 400)
	before := baseline()
	click(t, tt, "Export")
	settles(t, tt, "menu")
	click(t, tt, "JSON")
	if chosen != 1 || open || tt.Clipboard() != `["a","b"]` {
		t.Fatalf("chosen %d, open %v, clipboard %q", chosen, open, tt.Clipboard())
	}
	cues(t, before, sound.Open, sound.Pop)
}

func TestTableToolbarAndDensity(t *testing.T) {
	query, d := "", DensityDefault
	var hits int
	tt := ui.NewTester(func() {
		TableToolbar("People", &query, &d, TableToolbarOptions{OnFilters: func() { hits++ }})
	}, 900, 200)
	before := baseline()
	click(t, tt, "Filters")
	click(t, tt, "Roomy")
	if hits != 1 || d != DensityRoomy {
		t.Fatalf("filters %d, density %v", hits, d)
	}
	click(t, tt, "Search")
	tt.Type("ada")
	tt.Frame()
	if query != "ada" {
		t.Errorf("query %q", query)
	}
	cues(t, before, sound.Tap, sound.Select)
	th := ui.LightTheme()
	if DensityCompact.Pad(th) >= DensityDefault.Pad(th) || DensityRoomy.Pad(th) <= DensityDefault.Pad(th) {
		t.Error("densities out of order")
	}
	own := ui.NewTester(func() {
		TableToolbar("x", &query, &d, TableToolbarOptions{Densities: [3]string{"Dicht", "Normal", "Weit"}})
	}, 900, 200)
	if !own.HasText("Dicht") || own.HasText("Compact") {
		t.Errorf("density copy not passed: %q", own.Texts())
	}
	panics(t, "density", func() {
		render(func() { d := Density(9); DensitySwitch("x", &d, DensitySwitchOptions{}) })
	})
}
