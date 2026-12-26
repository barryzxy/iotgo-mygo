package data

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestCSVPreview(t *testing.T) {
	text, header := "name,age\nAda,36\nGrace,45", true
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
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
	settles(t, tt, "mapped")
	// 宿主从别处改映射，箭头也得跟着换色：补间闭包只认 track 镜像的
	// 那一路信号，直读宿主切片只能算到装配那一刻。
	a := hush(t, tt, "mapper")
	mapping[0] = ""
	moved(t, tt, a, "mapper")
	settles(t, tt, "unmapped")
	// trigger 的脸读的是 pick 那一份局部字符串；只把箭头接上 track 不够，
	// 下拉停在旧映射就等于宿主写进来了但件里没接住。
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "Map full name")
	if !ok || info.Value != "Skip" {
		t.Errorf("宿主清空映射后 trigger=%q 存在=%v，期望 \"Skip\"", info.Value, ok)
	}
	mapping[0] = "Name"
	tt.Advance(200 * time.Millisecond)
	if info, ok = tt.AccessByRole(ui.RolePopUpButton, "Map full name"); !ok || info.Value != "Name" {
		t.Errorf("宿主换映射后 trigger=%q 存在=%v，期望 \"Name\"", info.Value, ok)
	}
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
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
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
	// 两个 tester 各自当场结线：巡检报告存在全局切片里、按下标窗口取，先前那个的
	// 窗口会把后一个的记录也圈进来，混在一起报不清白。
	quiet(t, tt)
	own := uitest.Open(t, func() {
		TableToolbar("x", &query, &d, TableToolbarOptions{Densities: [3]string{"Dicht", "Normal", "Weit"}})
	}, 900, 200)
	if !own.HasText("Dicht") || own.HasText("Compact") {
		t.Errorf("density copy not passed: %q", own.Texts())
	}
	quiet(t, own)
	panics(t, "density", func() {
		render(func() { d := Density(9); DensitySwitch("x", &d, DensitySwitchOptions{}) })
	})
}
