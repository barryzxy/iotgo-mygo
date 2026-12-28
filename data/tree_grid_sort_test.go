package data

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// orderRows 按画面上的高低报出这些名字排成的行序。排序改的是行序，所以断言也按
// 行序读：谁在谁上面，比数文本出现的次序更贴近眼睛看见的东西。
func orderRows(t *testing.T, tt *ui.Tester, names ...string) []string {
	t.Helper()
	type row struct {
		name string
		y    float32
	}
	rows := make([]row, 0, len(names))
	for _, n := range names {
		rows = append(rows, row{n, find(t, tt, n).Y})
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		if a.y < b.y {
			return -1
		}
		if a.y > b.y {
			return 1
		}
		return 0
	})
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.name
	}
	return out
}

// settled 报出行序后还顺手等一次静止：排序带着箭头补间，画面没停就算不上这一笔。
func settled(t *testing.T, tt *ui.Tester, names ...string) []string {
	t.Helper()
	got := orderRows(t, tt, names...)
	settles(t, tt, "sorted")
	return got
}

// TestTreeGridSortsSiblings 检查排序只动同层兄弟：孩子在父亲下面跟着换序，
// 但不会被排到别的枝里去；表头那一点写回的是宿主自己的指针。
func TestTreeGridSortsSiblings(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "usb", size: 30}, {id: "com", size: 5}}},
		{id: "Drives", size: 1, kids: []gNode{{id: "nvme", size: 90}, {id: "sd", size: 7}}},
	}
	every := []string{"Ports", "usb", "com", "Drives", "nvme", "sd"}
	open := ui.NewSet[string]("Ports", "Drives")
	sort := ui.SortOrder{}
	heard := 0
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Sort:     &sort,
			Sorted:   func() { heard++ },
		})
	}, 500, 400)
	if got := settled(t, tt, every...); !slices.Equal(got, every) {
		t.Fatalf("untouched rows came out %v, want the host order %v", got, every)
	}
	if heard != 0 {
		t.Errorf("an untouched table reported Sorted %d times", heard)
	}
	// 幻影勾选列占的是它自己那一格：点「Size」报的得是宿主的 size，不能错一位。
	before := baseline()
	click(t, tt, "Size")
	if sort != (ui.SortOrder{Column: "size"}) {
		t.Fatalf("a header click left the host order %+v, want size ascending", sort)
	}
	if heard != 1 {
		t.Errorf("Sorted ran %d times, want once", heard)
	}
	cues(t, before, sound.Tick)
	want := []string{"Drives", "sd", "nvme", "Ports", "com", "usb"}
	if got := settled(t, tt, every...); !slices.Equal(got, want) {
		t.Errorf("size ascending came out %v, want %v", got, want)
	}
	click(t, tt, "Size")
	if !sort.Descending {
		t.Fatalf("a second click left the order %+v, want descending", sort)
	}
	if got := settled(t, tt, every...); !slices.Equal(got, every) {
		t.Errorf("size descending came out %v, want %v", got, every)
	}
	// 宿主从画面外面改排序：镜像缺了「宿主->信号」那一头，这一笔就永远落不到行上。
	sort = ui.SortOrder{Column: "name"}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	want = []string{"Drives", "nvme", "sd", "Ports", "com", "usb"}
	if got := settled(t, tt, every...); !slices.Equal(got, want) {
		t.Errorf("the host's own order came out %v, want %v", got, want)
	}
	quiet(t, tt)
}

// TestTreeGridKeepsBranchesApart 检查折叠与排序互不越界：排序不替人摊开枝，
// 折叠也不改已经定好的同层序。
func TestTreeGridKeepsBranchesApart(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "usb", size: 30}, {id: "com", size: 5}}},
		{id: "Drives", size: 1, kids: []gNode{{id: "nvme", size: 90}, {id: "sd", size: 7}}},
	}
	open := ui.NewSet[string]("Ports")
	sort := ui.SortOrder{Column: "size"}
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Sort:     &sort,
		})
	}, 500, 400)
	// 起手就带着排序：件按它排，而不是按宿主的原序画一遍再改。根行也跟着同层排，
	// 所以 Drives（1）在 Ports（2）上面，Ports 的孩子仍归 Ports。
	if got := settled(t, tt, "Ports", "usb", "com", "Drives"); !slices.Equal(got, []string{"Drives", "Ports", "com", "usb"}) {
		t.Fatalf("rows with a handed order came out %v", got)
	}
	if tt.HasText("nvme") {
		t.Errorf("sorting opened the branch that was shut")
	}
	click(t, tt, "Expand Drives")
	want := []string{"Drives", "sd", "nvme", "Ports", "com", "usb"}
	if got := settled(t, tt, "Ports", "usb", "com", "Drives", "nvme", "sd"); !slices.Equal(got, want) {
		t.Errorf("the branch opened into %v, want %v", got, want)
	}
	quiet(t, tt)
}
