package components

// sort.go 补上「按表头排序」里 MyGo 交给应用的那一半。
//
// ui.Table 会把用户点了哪一列、正序还是倒序记进 ListState.Sort / SortBy，
// 并在表头画出箭头，但不碰数据——排序是应用的职责。这里把这活收敛成
// 两个纯函数（怎么排）加一个 SortWatcher（什么时候该排），因为没有 UI
// 也能验证，宿主也不必每帧重排一万行。

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// ColumnLess 比较两行在某一列上的先后：column 是 TableColumn.ID
// （没填 ID 时是 Title）。返回负数表示 a 在前，0 表示这一列分不出高下。
//
// 分不出高下要老实返回 0，让下一列去比；不要用「相等返回 -1」之类的
// 偷懒写法，那会让稳定排序失去意义（同一份数据两次点表头会得到不同顺序）。
type ColumnLess[T any] func(a, b T, column string) int

// EffectiveSort 取出生效的排序列：多列排序（SortBy）优先，
// 没有则退回单列（Sort），都没有就是没排序。
//
// MyGo 在两者都设置时让 Sort 跟随 SortBy 的第一列，读的人却只能各读一处；
// 这里统一成一个列表，宿主与 SortWatcher 都只看它。
func EffectiveSort(s *ui.ListState) []ui.SortOrder {
	if s == nil {
		return nil
	}
	if s.SortBy != nil && len(*s.SortBy) > 0 {
		// 交副本而不是 *s.SortBy：宿主常按 append(*s.SortBy, ...) 原地改这一
		// 条切片，别名会让「上一次的排序」跟着变，Changed 便再也报不出变化。
		return slices.Clone(*s.SortBy)
	}
	if s.Sort != nil && s.Sort.Column != "" {
		return []ui.SortOrder{*s.Sort}
	}
	return nil
}

// SortRows 按 sorts 的列次序原地稳定排序 rows。
//
// sorts 为空、less 为 nil 或行数不足 2 时什么都不做——表格最常见的
// 「还没点过表头」状态不该被白排一次。
func SortRows[T any](rows []T, sorts []ui.SortOrder, less ColumnLess[T]) {
	if less == nil || len(sorts) == 0 || len(rows) < 2 {
		return
	}
	slices.SortStableFunc(rows, func(a, b T) int {
		for _, s := range sorts {
			c := less(a, b, s.Column)
			if c == 0 {
				// 这一列分不出高下，交给下一列，而不是就此判定相等。
				continue
			}
			if s.Descending {
				return -c
			}
			return c
		}
		return 0
	})
}

// SortedRows 返回排好序的新切片，原数据不动。
//
// 宿主手上那份顺序可能还有别的用处（导出要按原始序号、图例要跟数据同序），
// 所以给一个不改别人的版本。
func SortedRows[T any](rows []T, sorts []ui.SortOrder, less ColumnLess[T]) []T {
	out := slices.Clone(rows)
	SortRows(out, sorts, less)
	return out
}

// SortWatcher 记住上一次生效的排序，回答「这一帧要不要重排」。
//
// 排序一万行是每帧做不起的事，但只在 Sort 变化时排又不够：宿主可能在
// 同一个排序下换了数据。所以它只管排序描述，数据变了宿主自己再调
// SortRows 一遍即可（那是原地排序，不额外分配）。
// 零值可用，不含需要释放的资源。
type SortWatcher struct {
	last []ui.SortOrder
	// seen 区分「还没看过」与「看过且确实是空」（没排序）。没有它，
	// 第一帧就会把「无排序」当成变化，宿主白白重排一次。
	seen bool
}

// Changed 报告 s 里的排序与上次看到的不同。每次调用都会记下当前排序，
// 因此同一个排序连续问几帧只有第一次返回 true。
func (w *SortWatcher) Changed(s *ui.ListState) bool {
	cur := EffectiveSort(s)
	if w.seen && sameSortOrders(cur, w.last) {
		return false
	}
	w.last = slices.Clone(cur)
	w.seen = true
	return true
}

// SortRowsWhen 在排序变化时原地重排 rows，返回是否真的排了。
//
// 这是宿主最常写的一行：把 ListState 与列比较器交给它，行序就跟表头一致。
func (w *SortWatcher) SortRowsWhen[T any](rows []T, s *ui.ListState, less ColumnLess[T]) bool {
	if !w.Changed(s) {
		return false
	}
	SortRows(rows, EffectiveSort(s), less)
	return true
}

// sameSortOrders 逐列比较列名与方向：只比长度会把「按名称降序」和
// 「按大小降序」看成同一个排序。
func sameSortOrders(a, b []ui.SortOrder) bool {
	return slices.EqualFunc(a, b, func(x, y ui.SortOrder) bool {
		return x.Column == y.Column && x.Descending == y.Descending
	})
}
