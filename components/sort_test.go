package components

// sort_test.go 只验「按表头排序」里真会坏的那几件事：列的优先级、方向翻转、
// 稳定序、认不出的列不参与定序，以及 SortWatcher 到底什么时候说「该重排了」。
// 表头箭头画成什么样不在这里管。

import (
	"cmp"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

type sortRow struct {
	id    string
	group string
	name  string
	size  int64
}

// lessColumns 是宿主该写的那种比较器：按列 ID 取字段比，认不出的列返回 0。
func lessColumns(a, b sortRow, column string) int {
	switch column {
	case "group":
		return cmp.Compare(a.group, b.group)
	case "name":
		return cmp.Compare(a.name, b.name)
	case "size":
		return cmp.Compare(a.size, b.size)
	}
	return 0
}

func TestEffectiveSortPrefersMultiColumn(t *testing.T) {
	// MyGo 让 Sort 跟随 SortBy 首列，读的人只能各读一处；生效的必须是 SortBy。
	sorts := []ui.SortOrder{{Column: "group"}, {Column: "name"}}
	s := &ui.ListState{Sort: &ui.SortOrder{Column: "group"}, SortBy: &sorts}
	got := EffectiveSort(s)
	if len(got) != 2 || got[0].Column != "group" || got[1].Column != "name" {
		t.Fatalf("多列排序没生效: %+v", got)
	}
}

func TestEffectiveSortWithoutAnySort(t *testing.T) {
	// 没点过表头就是没排序：宁可返回空，也不要宿主去排一万行。
	single := &ui.ListState{Sort: &ui.SortOrder{}}
	emptyMany := &ui.ListState{SortBy: &[]ui.SortOrder{}}
	for name, s := range map[string]*ui.ListState{
		"没有状态": nil,
		"只有指针": {},
		"列名为空": single,
		"多列为空": emptyMany,
	} {
		t.Run(name, func(t *testing.T) {
			if got := EffectiveSort(s); len(got) != 0 {
				t.Fatalf("应当没有排序，得到 %+v", got)
			}
		})
	}
}

func TestSortRowsHonoursColumnOrder(t *testing.T) {
	// 先按分组升序，组内按大小降序——顺序反了结果就反了。
	rows := []sortRow{
		{id: "1", group: "b", name: "x", size: 1},
		{id: "2", group: "a", name: "y", size: 5},
		{id: "3", group: "b", name: "z", size: 9},
		{id: "4", group: "a", name: "w", size: 3},
	}
	SortRows(rows, []ui.SortOrder{{Column: "group"}, {Column: "size", Descending: true}}, lessColumns)
	if got := ids(rows); !slices.Equal(got, []string{"2", "4", "3", "1"}) {
		t.Fatalf("列次序或方向不对: %v", got)
	}
}

func TestSortRowsIsStable(t *testing.T) {
	// 同值行必须保持原来的先后，否则同一份数据两次点表头会给出两种顺序。
	rows := []sortRow{{id: "a", size: 7}, {id: "b", size: 7}, {id: "c", size: 7}}
	SortRows(rows, []ui.SortOrder{{Column: "size", Descending: true}}, lessColumns)
	if got := ids(rows); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("稳定排序被破坏了: %v", got)
	}
}

func TestSortRowsSkipsColumnItCannotCompare(t *testing.T) {
	// 认不出的列（改过 ID 的旧列、正在加载的列）要交给下一列，而不是当场判定相等。
	rows := []sortRow{{id: "2", name: "b"}, {id: "1", name: "a"}}
	SortRows(rows, []ui.SortOrder{{Column: "不存在"}, {Column: "name"}}, lessColumns)
	if got := ids(rows); !slices.Equal(got, []string{"1", "2"}) {
		t.Fatalf("未知列把后续排序挡住了: %v", got)
	}
}

func TestSortRowsLeavesDataAlone(t *testing.T) {
	// 没比较器、没排序、只有一行，都不该动数据——这是表格最常见的初始状态。
	want := []sortRow{{id: "b", name: "b"}, {id: "a", name: "a"}}
	cases := map[string]struct {
		rows  []sortRow
		sorts []ui.SortOrder
		less  ColumnLess[sortRow]
	}{
		"没有比较器": {rows: slices.Clone(want), sorts: []ui.SortOrder{{Column: "name"}}},
		"没有排序":  {rows: slices.Clone(want), less: lessColumns},
		"不足两行":  {rows: want[:1], sorts: []ui.SortOrder{{Column: "name"}}, less: lessColumns},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			before := slices.Clone(tc.rows)
			SortRows(tc.rows, tc.sorts, tc.less)
			if !slices.EqualFunc(tc.rows, before, func(a, b sortRow) bool { return a.id == b.id }) {
				t.Fatalf("数据被动过了: %v", ids(tc.rows))
			}
		})
	}
}

func TestSortedRowsKeepsOriginalOrder(t *testing.T) {
	// 导出要按原始序号、图例要跟数据同序，所以排序不能改掉宿主手上那份。
	rows := []sortRow{{id: "b", size: 2}, {id: "a", size: 1}}
	got := SortedRows(rows, []ui.SortOrder{{Column: "size"}}, lessColumns)
	if !slices.Equal(ids(got), []string{"a", "b"}) {
		t.Fatalf("返回的没排序: %v", ids(got))
	}
	if !slices.Equal(ids(rows), []string{"b", "a"}) {
		t.Fatalf("原数据被排了: %v", ids(rows))
	}
}

func TestSortWatcherReportsChanges(t *testing.T) {
	// 一次排序只该重排一遍；换列、反方向都算新排序。
	var w SortWatcher
	s := &ui.ListState{Sort: &ui.SortOrder{Column: "name"}}
	if !w.Changed(s) {
		t.Fatal("第一次见到排序应当要排")
	}
	if w.Changed(s) {
		t.Fatal("同一个排序不该每帧重排一次")
	}
	s.Sort.Descending = true
	if !w.Changed(s) {
		t.Fatal("翻转方向没被认出来")
	}
	s.Sort.Column = "size"
	if !w.Changed(s) {
		t.Fatal("换列没被认出来")
	}
}

func TestSortWatcherSeesInPlaceMultiColumnEdit(t *testing.T) {
	// 回归：SortBy 指向的切片被宿主原地改掉时，快照不能跟着变（曾经返回别名，于是永远「没变化」）。
	var w SortWatcher
	sorts := []ui.SortOrder{{Column: "name"}}
	s := &ui.ListState{SortBy: &sorts}
	if !w.Changed(s) {
		t.Fatal("第一次应当要排")
	}
	(*s.SortBy)[0] = ui.SortOrder{Column: "size", Descending: true}
	if !w.Changed(s) {
		t.Fatal("原地改排序列没被认出来")
	}
	if w.Changed(s) {
		t.Fatal("改完之后同一个排序不该再报变化")
	}
}

func TestSortWatcherFirstFrameWithoutSort(t *testing.T) {
	// 还没点过表头的那一帧不算「排序变了」，否则白排一次全表。
	var w SortWatcher
	s := &ui.ListState{Sort: &ui.SortOrder{}}
	if !w.Changed(s) {
		t.Fatal("总得给宿主一次初始化数据的机会")
	}
	if w.Changed(s) {
		t.Fatal("无排序被当成了持续变化")
	}
}

func TestSortRowsWhen(t *testing.T) {
	// 组合入口：排了要返回 true，第二帧不该再排。
	rows := []sortRow{{id: "b", size: 2}, {id: "a", size: 1}}
	s := &ui.ListState{Sort: &ui.SortOrder{Column: "size"}}
	var w SortWatcher
	if !w.SortRowsWhen(rows, s, lessColumns) {
		t.Fatal("排序变化时应当动手")
	}
	if !slices.Equal(ids(rows), []string{"a", "b"}) {
		t.Fatalf("没真的排序: %v", ids(rows))
	}
	if w.SortRowsWhen(rows, s, lessColumns) {
		t.Fatal("同一个排序第二帧还排了一次")
	}
}

func ids(rows []sortRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.id)
	}
	return out
}
