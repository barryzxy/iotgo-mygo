package components

// selection_test.go 验的是「选中集」在宿主侧最容易踩的三件事：取出来是 map
// 的乱序、删掉的行键还赖在里面、以及勾选框的三态算错。
// 勾选框画成什么样不在这里管。

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func newSelection[K comparable](keys ...K) *ui.Selection[K] {
	sel := &ui.Selection[K]{}
	for _, k := range keys {
		sel.Add(k)
	}
	return sel
}

func TestSelectedKeysFollowsRowOrder(t *testing.T) {
	// Selection.All() 是 map 遍历序，导出两次可能得到两种先后；这里以行序为准。
	sel := newSelection("a", "b", "c")
	got := SelectedKeys(sel, []string{"c", "x", "b", "a"})
	if !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Fatalf("没按看到的行序取，也没跳过没选中的行: %v", got)
	}
}

func TestSelectedKeysDeduplicatesRows(t *testing.T) {
	// 分组表会把同一个键渲染两次（sticky 组头），选中项不该出现两遍。
	sel := newSelection("a")
	got := SelectedKeys(sel, []string{"a", "a", "b"})
	if !slices.Equal(got, []string{"a"}) {
		t.Fatalf("重复行被取了两遍: %v", got)
	}
}

func TestSelectedItemsSkipsRemovedRows(t *testing.T) {
	// 删除后还没清理选择就点「批量下发」，早已不在表里的键不能被带出去。
	type device struct {
		id   string
		name string
	}
	sel := newSelection("a", "b", "gone")
	rows := []device{{"a", "闸机一"}, {"b", "闸机二"}}
	got := SelectedItems(sel, rows, func(d device) string { return d.id })
	if len(got) != 2 || got[0].id != "a" || got[1].id != "b" {
		t.Fatalf("按行序取条目不对: %+v", got)
	}
}

func TestSelectedItemsKeepsRowsSharingAKey(t *testing.T) {
	// 与 SelectedKeys 有意不同：两份数据共用一个 ID 时两行都亮着，要带出的也是两条。
	sel := newSelection("dup")
	rows := []sortRow{{id: "dup", name: "一"}, {id: "dup", name: "二"}}
	got := SelectedItems(sel, rows, func(r sortRow) string { return r.id })
	if len(got) != 2 {
		t.Fatalf("应当两行都取到，取了 %d 条", len(got))
	}
}

func TestPruneSelectionDropsGoneKeys(t *testing.T) {
	// MyGo 说清消失条目的键会一直留着，删完行得能把它请出去并知道请掉几个。
	sel := newSelection("a", "b", "c")
	if got := PruneSelection(sel, []string{"a", "c"}); got != 1 {
		t.Fatalf("应当清掉 1 个，清了 %d", got)
	}
	if sel.Len() != 2 || sel.Has("b") || !sel.Has("a") || !sel.Has("c") {
		t.Fatalf("剩下的键不对: %v", slices.Collect(sel.All()))
	}
	if got := PruneSelection(sel, []string{"a", "c"}); got != 0 {
		t.Fatalf("没东西可清时应当返回 0，返回了 %d", got)
	}
}

func TestToggleKeyReportsResult(t *testing.T) {
	// 表头全选勾选框要按结果决定画不画对勾，所以得把切换后的状态报回去。
	sel := &ui.Selection[string]{}
	if !ToggleKey(sel, "a") {
		t.Fatal("首次切换应当变成选中")
	}
	if !sel.Has("a") {
		t.Fatal("报已选中却没写进选择集")
	}
	if ToggleKey(sel, "a") {
		t.Fatal("再切一次应当变成未选中")
	}
	if sel.Len() != 0 {
		t.Fatalf("取消后集合不空: %v", slices.Collect(sel.All()))
	}
}

func TestSelectKeysReplacesSelection(t *testing.T) {
	// 过滤后按 Cmd+A，选中的应当只有看得见的那些，上一次的结果不该残留。
	sel := newSelection("旧1", "旧2")
	SelectKeys(sel, []string{"a", "b"})
	if sel.Len() != 2 || !sel.Has("a") || !sel.Has("b") || sel.Has("旧1") || sel.Has("旧2") {
		t.Fatalf("没换成干净的选择: %v", slices.Collect(sel.All()))
	}
	SelectKeys(sel, nil)
	if sel.Len() != 0 {
		t.Fatal("传空应当等于清空")
	}
}

func TestSelectAllState(t *testing.T) {
	all := []string{"a", "b", "c"}
	cases := map[string]struct {
		sel  *ui.Selection[string]
		rows []string
		want bool
		some bool
	}{
		"一个没选":   {sel: &ui.Selection[string]{}, rows: all},
		"选了一部分":  {sel: newSelection("a"), rows: all, some: true},
		"全选了":    {sel: newSelection("a", "b", "c"), rows: all, want: true},
		"选了表外的行": {sel: newSelection("a", "b", "c", "别处的"), rows: all, want: true},
		"没有行":    {sel: newSelection("a"), rows: nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := AllSelected(tc.sel, tc.rows); got != tc.want {
				t.Fatalf("AllSelected = %v，想要 %v", got, tc.want)
			}
			if got := SomeSelected(tc.sel, tc.rows); got != tc.some {
				t.Fatalf("SomeSelected = %v，想要 %v", got, tc.some)
			}
		})
	}
}

func TestSelectionHelpersAcceptNil(t *testing.T) {
	// 宿主还没分配 Selection 时（零值结构体里的 nil 指针）不能崩。
	if got := SelectedKeys[string](nil, []string{"a"}); got != nil {
		t.Fatalf("SelectedKeys(nil) = %v", got)
	}
	if got := SelectedItems[string, sortRow](nil, []sortRow{{id: "a"}}, func(r sortRow) string { return r.id }); got != nil {
		t.Fatalf("SelectedItems(nil) = %v", got)
	}
	if got := PruneSelection[string](nil, []string{"a"}); got != 0 {
		t.Fatalf("PruneSelection(nil) = %d", got)
	}
	if ToggleKey[string](nil, "a") {
		t.Fatal("ToggleKey(nil) 不该说已选中")
	}
	SelectKeys[string](nil, []string{"a"})
	if AllSelected[string](nil, []string{"a"}) || SomeSelected[string](nil, []string{"a"}) {
		t.Fatal("nil 选择集不该报选中")
	}
}
