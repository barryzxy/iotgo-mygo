package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridTableOptions 用于配置 GridTable。
type GridTableOptions struct {
	// Empty 无行时表头下的文案。
	Empty string
	// Fill 吃满父布局高度，让行有可滚动盒子。
	Fill bool
	// Sort 是表头点击写入的排序，宿主也可自行设置。
	Sort *ui.SortOrder
	// Chosen 是当前行，-1 表示没有。
	Chosen *int
	// Picked 在用户选行后回调。
	Picked func(row int)
	// Sorted 在排序变化后回调。
	Sorted func()
	// Submitted 在 Enter 或双击选中行时回调。
	Submitted func(row int)
}

// GridTable 是数据网格：内核 ui.Table 加库 frame。
// Table 手绘每行，GridTable 交给内核，仅构建视口行；
// 列宽可横滚，用户拖表头边改宽、拖表头移列。
// 网格在这些列上，而非 GridView 瓦片。
//
// 列属内核，各保 ID（无则用 Title）、对齐与用户给的宽与位。
// 重复 ID 会共用一个抽屉，故 headings 拒绝重复。
// cell 画单元格含字体颜色，列按声明而非当前状态传入。
//
// Sort 与 Chosen 在 frame 外，同 Table：点击写 Sort（列 ID）
// 与 Chosen。行排序仍归宿主。数据源换页时用 c.Key 重挂，
// 滚动随新数据重置。
//
// Changed 报告新排序、新选中或用户改的列宽/列位，
// 保存表形状的应用只需听一处。
func GridTable(label string, cols []ui.TableColumn, n int, cell func(row, col int), o GridTableOptions) ui.Element {
	c := ui.Current()
	headings("GridTable", label, cols)
	if n < 0 || cell == nil {
		panic(fmt.Sprintf("data: GridTable %q needs a row count and cells", label))
	}
	def(&o.Empty, "No rows")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	filled := o.Fill && n > 0
	if filled {
		// frame 吃满分配高度，而非随行高，边框贴页面底。
		root.Style(style.Grow(1), style.MinHeight(0))
	}
	var sort *ui.Signal[ui.SortOrder]
	if o.Sort != nil {
		sort = host(o.Sort)
	}
	var chosen *ui.Signal[int]
	if o.Chosen != nil {
		chosen = host(o.Chosen)
	}
	root.Children(func() {
		list := ui.Table(index(n), func(i int) int { return i }, cols, func(i int, col int) { cell(i, col) })
		if filled {
			list.Style(style.Grow(1), style.MinHeight(0))
		}
		if sort != nil {
			list.Sort(sort)
		}
		if chosen != nil {
			list.Select(chosen)
		}
		if chosen != nil && o.Submitted != nil {
			list.OnActivate(func(i int) { o.Submitted(i) })
		}
		if n == 0 {
			kit.Muted(o.Empty).Style(style.Padding(t.Space(3)))
		}
		// 表头写入的排序从 signal 回读，宿主自设与用户点击同等。
		// kit.WhenMoved 跳过装配当帧，避免 ui.Watch 把前值当零。
		if sort != nil {
			kit.WhenMoved(sort.Get, func(v, _ ui.SortOrder) {
				sound.Play(sound.Tick)
				kit.Log("GridTable", "sorted", "order", turned(v))
				root.SetChanged()
				if o.Sorted != nil {
					o.Sorted()
				}
			})
		}
		if chosen != nil {
			kit.WhenMoved(chosen.Get, func(v, _ int) {
				if !valid(v, n) {
					return
				}
				sound.Play(sound.Select)
				kit.Log("GridTable", "chose", "index", v)
				root.SetChanged()
				if o.Picked != nil {
					o.Picked(v)
				}
			})
		}
		// 用户改列宽/列位也由内核上报，算作表变化而非选中/排序。
		list.OnChange(func() { root.SetChanged() })
	})
	return root
}

// headings 校验网格列：内核按 ID 画标题、定宽并排布。
func headings(component, label string, cols []ui.TableColumn) {
	if label == "" || len(cols) == 0 {
		panic(fmt.Sprintf("data: %s %q needs columns", component, label))
	}
	seen := map[string]bool{}
	for _, col := range cols {
		if col.Title == "" || col.Width < 0 || col.MinWidth < 0 || col.MaxWidth < 0 ||
			!finite(col.Width) || !finite(col.MinWidth) || !finite(col.MaxWidth) {
			panic(fmt.Sprintf("data: %s %q columns need titles and finite widths", component, label))
		}
		id := col.ID
		if id == "" {
			id = col.Title
		}
		if seen[id] {
			panic(fmt.Sprintf("data: %s %q columns keep their width, place and order by ID, so two cannot share one", component, label))
		}
		seen[id] = true
	}
}

// turned 把排序写成列 ID 加升/降后缀。
func turned(o ui.SortOrder) string {
	if o.Column == "" {
		return ""
	}
	if o.Descending {
		return o.Column + "^"
	}
	return o.Column + "v"
}
