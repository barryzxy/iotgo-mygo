package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridMode 是单元格之间画不画细线。零值就是画，所以一个没写字段的表带着网格。
type GridMode int

const (
	// GridLines 给每个单元格补上右缘与底缘的细线，表头也一并有——线跟外框与
	// 表头下那条同色同宽（1 DIP 的 Border），否则网格只铺到正文、表头像浮在上面。
	GridLines GridMode = iota
	// GridPlain 什么都不补，只留内核在表头下画的那条通栏线：行很密、或表只有
	// 两三列时用它，一层线把字压糊不如没有。
	GridPlain
)

// GridTableOptions 用于配置 GridTable。
type GridTableOptions struct {
	// Empty 无行时表头下的文案。
	Empty string
	// Fill 吃满父布局高度，让行有可滚动盒子。
	Fill bool
	// KeepBars 让横竖滚动条常驻：内核默认只在指针悬停时显形，
	// 于是「表还能横向滚」这件事根本看不见，条留着才有人知道拖。
	KeepBars bool
	// Grid 是单元格之间的细线怎么画，零值 GridLines 即画：一张表里总是几列数字，
	// 列与列之间什么都没有，横滚之后只能靠表头对齐读「这一格属于哪一列」。
	// 嫌线糊才写 GridPlain。
	Grid GridMode
	// Sort 是表头点击写入的排序，宿主也可自行设置。
	Sort *ui.SortOrder
	// Columns 存用户拖出来的列序与列宽（内核 ui.TableLayout，按列 ID 记）。
	// 必传不可省：内核每轮装配都重建 tableCore，没有这里给的 signal，
	// 拖完松手那一帧宽度与列位就回到了声明值——看着像「拖了没反应」。
	Columns *ui.Signal[ui.TableLayout]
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
	// 网格默认开着，只有明说 GridPlain 的那张表才素面。
	grid := o.Grid == GridLines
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
		list := ui.Table(index(n), func(i int) int { return i }, cols, func(i int, col int) {
			if grid {
				// 线画在内容之前：后画的字压在线之上，悬停与选中的底色也不会把字盖住。
				gridEdge()
				// 末行的底线要分两种表：撑满高度的表里它下面是空白，不画末行就像没封口；
				// 随行高收拢的表里它正压在外框底上，两道同色叠成 2 DIP 粗边，反倒像画错。
				if filled || i < n-1 {
					gridFloor()
				}
			}
			cell(i, col)
		})
		if grid {
			// 表头的竖线得单独补：正文的线是 cell 函数自己画的，表头却由内核装配，
			// 宿主唯一能伸进去的是 HeaderCell。它只往已经建好的表头上加东西，所以
			// 紧跟在 ui.Table 之后调，不能等到下一轮。
			list.HeaderCell(func(ui.Element, int) { gridEdge() })
		}
		if filled {
			list.Style(style.Grow(1), style.MinHeight(0))
		}
		if o.KeepBars {
			// 条挂在行容器上，不是 frame root：root 自己没溢出可滚。
			list.KeepScrollbars(true)
		}
		if o.Columns != nil {
			// 内核在 signal 里存住形状，并只在用户松手那一回写一次；
			// 宿主想落盘就在自己的 Effect 里读它。
			list.Columns(o.Columns)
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
