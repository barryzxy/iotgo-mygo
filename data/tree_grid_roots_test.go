package data

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// sameNodes 比两批根行：信号默认拿 == 比，而 gNode 带着切片比不了，
// 所以得把 Equal 递给 NewSignalFunc。比 id 与 size 就够：测试换根只动这两样。
func sameNodes(a, b []gNode) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].id != b[i].id || a[i].size != b[i].size {
			return false
		}
	}
	return true
}

// TestTreeGridRootsAreLive 检查根行是信号时的两件事：换根行区真的重摊，而不是把
// 装配那一刻的切片记死；「没有行」那句话也跟着根空不空出现与退场。
func TestTreeGridRootsAreLive(t *testing.T) {
	roots := ui.NewSignalFunc([]gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "502", size: 11}}},
	}, sameNodes)
	open := ui.NewSet[string]("Ports")
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", roots, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
		})
	}, 500, 400)
	if !tt.HasText("502") {
		t.Fatalf("the signal's rows never showed: %q", tt.Texts())
	}
	if tt.HasText("No rows") {
		t.Errorf("a table with rows says it is empty: %q", tt.Texts())
	}
	roots.Set(nil)
	tt.Frame()
	if tt.HasText("502") || !tt.HasText("No rows") {
		t.Errorf("emptying the roots left rows or no note: %q", tt.Texts())
	}
	// 表头仍在：列宽与列位是宿主刚拖出来的，没行也不该整块不见。
	if !tt.HasText("Name") {
		t.Errorf("the empty table dropped its header: %q", tt.Texts())
	}
	roots.Set([]gNode{{id: "Drives", size: 3, kids: []gNode{{id: "C:", size: 40}}}})
	open.Add("Drives")
	tt.Frame()
	if !tt.HasText("C:") || tt.HasText("No rows") || tt.HasText("502") {
		t.Errorf("new roots did not reach the rows: %q", tt.Texts())
	}
	settles(t, tt, "换根")
}

// TestTreeGridHeaderFollowsNewRoots 检查表头那颗全选框认的是当下的根：换了一轮根而
// 集合里剩的全是旧名字时，它不能还按上一趟摊平的旧账说「全勾了」。
// 半勾那一读不算：勾选集是宿主持有的，本件不该替他判定那些没在这张表上的 key 是废的。
func TestTreeGridHeaderFollowsNewRoots(t *testing.T) {
	roots := ui.NewSignalFunc([]gNode{{id: "Ports", size: 2}, {id: "Drives", size: 3}}, sameNodes)
	open := ui.NewSet[string]()
	sel := ui.NewSet[string]("Ports", "Drives")
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", roots, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			Selected: sel,
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
		})
	}, 500, 400)
	if !box(t, tt, "Select all rows").Checked {
		t.Fatalf("both roots in the set, the header box still reads as unchecked")
	}
	// 换进来的新根一个没勾：集合里剩的是旧名字，全选那一按不能还亮着。
	// 少了「在绑定里现读根行」这一步，镜像只盯着集合，这一读就停在换根之前。
	roots.Set([]gNode{{id: "Cache", size: 8}, {id: "Queues", size: 9}})
	tt.Frame()
	if a := box(t, tt, "Select all rows"); a.Checked {
		t.Errorf("new roots left the header box reading checked: %+v", a)
	}
	settles(t, tt, "换根后的表头")
}
