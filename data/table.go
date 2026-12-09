package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column 是手绘表的一列；Width 为零则均分剩余宽度。
type Column struct {
	Title string
	Width float32
	// End 把单元格靠尾对齐。
	End bool
	// ID 是排序键；空则用 Title（与 GridTable 的列 ID 心智对齐）。
	ID string
	// Sortable 为 false 时该列不可点排序；sort 非空时默认 true。
	Sortable *bool
}

func (c Column) sortKey() string {
	if c.ID != "" {
		return c.ID
	}
	return c.Title
}

func (c Column) canSort() bool {
	if c.Sortable == nil {
		return true
	}
	return *c.Sortable
}

// TableOptions 调手绘 Table。
type TableOptions struct {
	// Empty 无行时的文案。
	Empty string
	// Height 把行滚进定高；零则全部展开。
	Height float32
	// Chosen 是选中行，-1 表示无；滚动表自己管方向键。
	Chosen *int
	// Fill 在 Height 为零时吃满父布局并虚拟化行。Height 优先。
	Fill bool
	// Density 控制行内边距；nil 用主题默认。
	Density *Density
	// Picked 报告用户选中的行。
	Picked func(row int)
	// Sorted 在表头写入新排序后回调。
	Sorted func()
	// Submitted 报告回车或双击选中行。
	Submitted func(row int)
}

// Table 点表头排序；行序由调用方维护。
func Table(label string, cols []Column, n int, sort *ui.SortOrder, cell func(row, col int), o TableOptions) ui.Element {
	c := ui.Current()
	columns("Table", label, cols)
	if n < 0 || cell == nil {
		panic(fmt.Sprintf("data: Table %q needs a row count and cells", label))
	}
	def(&o.Empty, "No rows")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	var chosen *ui.Signal[int]
	if o.Chosen != nil {
		chosen = host(o.Chosen)
	}
	h := tableHeight(o.Height, o.Fill)
	sized := h != 0
	row := func(i int) {
		var lit func() bool
		if chosen != nil && !sized {
			lit = func() bool { return chosen.Get() == i }
		}
		r := line(hovered(lit), cols, nil, func(col int) { cell(i, col) }, o.Density)
		if chosen != nil && !sized {
			r.OnClick(func() { chosen.Set(i) })
		}
	}
	if sized {
		root.Style(s.Grow(1), s.MinHeight(0))
	}
	root.Children(func() {
		head(root, "Table", cols, sort, nil, o.Sorted)
		p := picks{chosen: chosen, activate: o.Submitted}
		body(root, n, h, p, row)
		if chosen != nil && o.Picked != nil {
			kit.WhenMoved(chosen.Get, func(v, _ int) {
				if !valid(v, n) {
					return
				}
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Table", "chose", "index", v)
				o.Picked(v)
			})
		}
		if n == 0 {
			kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
		}
	})
	return root
}

// picks 是滚动列表回传的选行与激活。
type picks struct {
	chosen   *ui.Signal[int]
	activate func(row int)
}
