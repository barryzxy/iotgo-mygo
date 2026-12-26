package navigation

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestIconToolbar(t *testing.T) {
	used := [2]int{-1, -1}
	groups := [][]NavItem{{{"Bold", "bold"}, {"Italic", "italic"}}, {{"Link", "link"}}}
	tt := uitest.Open(t, func() { IconToolbar("Format", groups, &used) }, 400, 100)
	before := baseline()
	click(t, tt, "Link")
	click(t, tt, "Italic")
	if used != [2]int{0, 1} {
		t.Errorf("used %v", used)
	}
	cues(t, before, sound.Tap, sound.Tap)
	quiet(t, tt)
	panics(t, "empty group", func() { render(func() { u := [2]int{}; IconToolbar("x", [][]NavItem{{}}, &u) }) })
}

func TestDockBar(t *testing.T) {
	opened := -1
	apps := []NavItem{{"Files", "folder"}, {"Mail", "mail"}}
	tt := uitest.Open(t, func() { DockBar("Dock", apps, &opened) }, 400, 120)
	before := baseline()
	click(t, tt, "Mail")
	if opened != 1 {
		t.Errorf("opened %d", opened)
	}
	cues(t, before, sound.Tap)
	quiet(t, tt)
	panics(t, "bad opened", func() { render(func() { o := 2; DockBar("x", apps, &o) }) })
}

// menuCase 驱动一个弹出菜单：打开，然后选择。
type menuCase struct {
	name, trigger, pick string
	view                func() ui.Element
	pickCue             sound.Cue
	picked              func() bool
}

func TestMenusPick(t *testing.T) {
	apps, appsOpen, app := []NavItem{{"Mail", "mail"}, {"Calendar", "calendar"}}, false, -1
	spaces, spacesOpen, space := []string{"Acme", "Globex"}, false, 0
	accountOpen, item := false, -1
	langs, langOpen, lang := []string{"English", "Deutsch"}, false, 0
	for _, m := range []menuCase{
		{"AppSwitcher", "Apps", "Calendar", func() ui.Element { return AppSwitcher("Apps", apps, &app, &appsOpen) }, sound.Select, func() bool { return app == 1 && !appsOpen }},
		{"WorkspaceSwitcher", "Workspace", "Globex", func() ui.Element {
			return WorkspaceSwitcher("Workspace", spaces, &space, &spacesOpen)
		}, sound.Select, func() bool { return space == 1 && !spacesOpen }},
		{"AccountNav", "Ada Lovelace", "Sign out", func() ui.Element {
			return AccountNav("Ada Lovelace", nil, []string{"Profile", "Sign out"}, &item, &accountOpen)
		}, sound.Tap, func() bool { return item == 1 && !accountOpen }},
		{"LanguageMenu", "Language", "Deutsch", func() ui.Element { return LanguageMenu("Language", langs, &lang, &langOpen) }, sound.Select, func() bool { return lang == 1 && !langOpen }},
	} {
		tt := uitest.Open(t, func() { m.view() }, 500, 400)
		before := baseline()
		click(t, tt, m.trigger)
		if !tt.HasText(m.pick) {
			t.Fatalf("%s: popup did not open: %q", m.name, tt.Texts())
		}
		click(t, tt, m.pick)
		settles(t, tt, m.name)
		if !m.picked() {
			t.Errorf("%s: pick not reported", m.name)
		}
		cues(t, before, sound.Open, m.pickCue)
	}
	tw := uitest.Open(t, func() { WorkspaceSwitcher("W", spaces, &space, &spacesOpen) }, 300, 100)
	if !tw.HasText("Globex") {
		t.Error("the trigger does not show the picked workspace")
	}
	quiet(t, tw)
}

func TestSortMenu(t *testing.T) {
	key, desc, open := 0, false, false
	tt := uitest.Open(t, func() { SortMenu("Sort", []string{"Name", "Date"}, &key, &desc, &open, SortMenuOptions{}) }, 400, 400)
	before := baseline()
	click(t, tt, "Sort")
	click(t, tt, "Descending")
	if !desc || open || !tt.Animating() {
		t.Fatalf("desc %v, open %v, turning %v", desc, open, tt.Animating())
	}
	settles(t, tt, "turned")
	click(t, tt, "Sort")
	click(t, tt, "Date")
	if key != 1 || open {
		t.Errorf("key %d, open %v", key, open)
	}
	cues(t, before, sound.Open, sound.Select, sound.Open, sound.Select)
}

func TestZoomControl(t *testing.T) {
	zoom := 1.0
	tt := uitest.Open(t, func() { ZoomControl("Zoom", &zoom, ZoomControlOptions{}) }, 400, 100)
	before := baseline()
	click(t, tt, "Fit")
	click(t, tt, "Zoom in")
	// 百分比经 content transition 翻动，那种绘制不索要帧，所以断言的是落定的
	// 那个数字，而不是 Animating。
	if zoom != 1.25 || !tt.HasText("125") {
		t.Fatalf("zoom %v, percent %q", zoom, tt.Texts())
	}
	click(t, tt, "Zoom out")
	click(t, tt, "Zoom out")
	click(t, tt, "Fit")
	if zoom != 1 {
		t.Errorf("zoom %v", zoom)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	// 宿主从别处改缩放：数字与两颗箭头的禁用态都得跟上。镜像缺宿主那一头的
	// 轮询时，探针实测数字停在 100。
	zoom = 2.0
	tt.Advance(2 * time.Second)
	if !tt.HasText("200") {
		t.Errorf("宿主改写后 %q", tt.Texts())
	}
	quiet(t, tt)
	for name, z := range map[string]float64{"too far": 5, "NaN": math.NaN()} {
		panics(t, name, func() { render(func() { ZoomControl("x", &z, ZoomControlOptions{}) }) })
	}
	fit := 1.0
	tf := uitest.Open(t, func() { ZoomControl("Zoom", &fit, ZoomControlOptions{FitTo: 0.9}) }, 400, 100)
	click(t, tf, "Fit")
	click(t, tf, "Fit")
	if fit != 0.9 {
		t.Errorf("fit %v", fit)
	}
	quiet(t, tf)
	panics(t, "infinite step", func() {
		render(func() { z := 1.0; ZoomControl("x", &z, ZoomControlOptions{Step: math.Inf(1)}) })
	})
}

func TestFilterBar(t *testing.T) {
	var selected []string
	tt := uitest.Open(t, func() { FilterBar("Status", []string{"Open", "Closed"}, &selected, FilterBarOptions{}) }, 500, 100)
	if tt.HasText("Clear all") {
		t.Fatal("clear shows with nothing selected")
	}
	before := baseline()
	click(t, tt, "Open")
	if len(selected) != 1 || !tt.HasText("Clear all") {
		t.Fatalf("selected %v, %q", selected, tt.Texts())
	}
	click(t, tt, "Clear all")
	settles(t, tt, "cleared")
	if len(selected) != 0 || tt.HasText("Clear all") {
		t.Errorf("selected %v, %q", selected, tt.Texts())
	}
	cues(t, before, sound.Toggle, sound.Tap)
}

func TestViewSwitch(t *testing.T) {
	view := 0
	tt := uitest.Open(t, func() { ViewSwitch("View", &view, ViewSwitchOptions{}) }, 300, 100)
	before := baseline()
	click(t, tt, "Board")
	if view != 2 {
		t.Errorf("view %d", view)
	}
	cues(t, before, sound.Select)
	quiet(t, tt)
}
