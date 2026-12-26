package choice

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSelectValue(t *testing.T) {
	type port struct {
		n    int
		name string
	}
	ports := []port{{1, "Serial"}, {2, "Parallel"}}
	picked, seen := ports[0], []port{}
	tt := uitest.Open(t, func() {
		Select("Port", SelectOptions[port]{
			Items: ports, Selected: &picked, Text: func(p port) string { return p.name },
			Changed: func(p port) { seen = append(seen, p) },
		})
	}, 300, 260)
	before := baseline()
	click(t, tt, "Port")
	settles(t, tt, "Select popup")
	click(t, tt, "Parallel")
	if picked.n != 2 || len(seen) != 1 || seen[0].n != 2 {
		t.Fatalf("picked %+v seen %+v", picked, seen)
	}
	cues(t, before, sound.Open, sound.Select, sound.Close)
	quiet(t, tt)
}

func TestSelectSearchValues(t *testing.T) {
	sizes, size := []int{10, 20, 200}, 10
	tt := uitest.Open(t, func() {
		Select("Size", SelectOptions[int]{
			Items: sizes, Selected: &size, Search: true,
			Text: func(n int) string { return fmt.Sprintf("%d px", n) },
		})
	}, 300, 300)
	click(t, tt, "Size")
	tt.Type("200")
	tt.Advance(2 * time.Second)
	click(t, tt, "200 px")
	if size != 200 {
		t.Fatalf("size %d", size)
	}
	if tt.HasText("10 px") {
		t.Errorf("the filter left unmatches in: %q", tt.Texts())
	}
	// The app picking elsewhere has to reach the words in the box.
	size = 10
	tt.Advance(2 * time.Second)
	if !tt.HasExactText("10 px") {
		t.Errorf("the trigger still shows the old choice: %q", tt.Texts())
	}
	quiet(t, tt)
}

// 不传那两句时用内置值：过滤框没有名字就读不出无障碍名，空结果没有文字就只剩
// 一片空白。文档早写了“Search”/“No results”，这里钉住它。
func TestSelectSearchDefaultWords(t *testing.T) {
	sizes, size := []int{10, 20}, 10
	tt := uitest.Open(t, func() {
		Select("Size", SelectOptions[int]{
			Items: sizes, Selected: &size, Search: true,
			Text: func(n int) string { return fmt.Sprintf("%d px", n) },
		})
	}, 300, 300)
	click(t, tt, "Size")
	click(t, tt, "Search")
	tt.Type("zzz")
	tt.Advance(2 * time.Second)
	if !tt.HasText("No results") {
		t.Errorf("nothing matched yet the panel says nothing about it: %q", tt.Texts())
	}
	quiet(t, tt)
}

// 钉死的宽度必须真钉死：MyGo 取较大的 min-width，门面那条 35 格的下限会把
// 46 的框抬回 140，挤不进那一行就被 Clip 剪成 0×0，读屏与测试都再也点不到它。
// 搜索档的门面是个 ButtonBase，不自己声明角色就只是个普通按钮。
func TestSelectPinnedFaceIsAPopUpButton(t *testing.T) {
	sizes := []int{10, 20}
	for _, search := range []bool{false, true} {
		size := 10
		tt := uitest.Open(t, func() {
			ui.Row().Style(style.Overflow(style.Clip)).Children(func() {
				Select("Size", SelectOptions[int]{
					Items: sizes, Selected: &size, Search: search, Width: 46,
					Text: func(n int) string { return fmt.Sprintf("%d px", n) },
				})
			})
		}, 200, 120)
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RolePopUpButton, "Size")
		if !ok {
			t.Fatalf("search=%v: no pop-up button named Size", search)
		}
		if a.Bounds.W > 46 {
			t.Errorf("search=%v: the pinned 46 came out %v", search, a.Bounds.W)
		}
		if a.Value != "10 px" {
			t.Errorf("search=%v: reads %q, want the shown item", search, a.Value)
		}
		if a.Expanded {
			t.Errorf("search=%v: expanded while closed", search)
		}
		click(t, tt, "Size")
		tt.Frame()
		if a, ok = tt.AccessByRole(ui.RolePopUpButton, "Size"); !ok || !a.Expanded {
			t.Errorf("search=%v: expanded=%v once open", search, a.Expanded)
		}
	}
}

func TestSelectPanics(t *testing.T) {
	panics(t, "no Text for ints", func() {
		n := 1
		ui.Render(func() {
			Select("Size", SelectOptions[int]{Items: []int{1, 2}, Selected: &n})
		}, 50, 50, 1)
	})
	panics(t, "repeated items", func() {
		s := "A"
		ui.Render(func() {
			Select("x", SelectOptions[string]{Items: []string{"A", "A"}, Selected: &s})
		}, 50, 50, 1)
	})
}
