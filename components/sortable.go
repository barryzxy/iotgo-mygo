package components

import "github.com/egoist/mygo/ui"

// SortableListProps 配置一个可拖拽排序的列表。
type SortableListProps[T any] struct {
	// Items 是被就地重排的切片指针，组件通过交换元素改变顺序。
	Items *[]T
	// Render 绘制某一行主体（不含拖拽手柄），index 为当前视觉序号。
	Render func(c *ui.Context, item T, index int)
	// RowHeight 是每行固定高度（不含间距）；0 使用默认 40。拖拽按行高步进交换。
	RowHeight float32
	// Gap 是行间距；0 使用默认 6。
	Gap float32
	// HandleLabel 是拖拽手柄的无障碍名；空时使用 "Reorder item"。
	HandleLabel string
	// OnReorder 在一次交换发生后回调 (from, to)。
	OnReorder func(from, to int)
	// Disabled 禁止拖拽。
	Disabled bool
}

// sortState 保存跨帧的拖拽进度：当前被拖条目序号与已累计的位移。
type sortState struct {
	from   int
	offset float32
	active bool
}

// SortableList 用鼠标拖动手柄重排 *Items 的顺序。
//
// 采用固定行高步进模型：累计竖向位移超过一个行步长（含间距）时与相邻项交换，
// 并把位移减去一个步长，从而连续拖拽可跨多行。重排核心是纯函数 reorderSwap，
// 在 sortable_test.go 单独验证；UI 只负责把手位移到交换的转换。
// 调用前需 c.Key("sortable") 给予稳定身份。
func SortableList[T any](c *ui.Context, p SortableListProps[T]) ui.Element {
	if p.Items == nil {
		panic("components.SortableList: Items must not be nil")
	}
	t := c.Theme()
	rowH := orDefault(p.RowHeight, 40)
	gap := orDefault(p.Gap, 6)
	step := rowH + gap
	handleLabel := orDefaultStr(p.HandleLabel, "Reorder item")

	col := ui.Column(c).Gap(gap).Shrink(0).AlignSelf(ui.Stretch).Label("Sortable list")
	st := ui.Local(col, "sort", func() sortState { return sortState{from: -1} })
	items := *p.Items
	anyHeld := false

	col.Children(func() {
		for i := range items {
			idx := i
			row := ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).AlignSelf(ui.Stretch).
				Height(rowH).Radius(t.Radius).Background(t.Surface).Border(1, t.Border)
			row.Children(func() {
				handle := ui.ButtonBase(c.Key(idx)).Label(handleLabel).Tooltip(handleLabel).
					Size(20, rowH).Cursor(ui.CursorPointer).TextColor(t.TextMuted)
				handle.Children(func() {
					// 用 Unicode 省略号近似"六点抓手"，避免引入图标库。
					ui.Text(c, "⠿").FontSize(t.FontSize + 2).SingleLine()
				})
				dx, dy, held := handle.Dragged()
				_ = dx
				if held && !p.Disabled {
					anyHeld = true
					if !st.active {
						st.active, st.from, st.offset = true, idx, 0
					}
					if st.from == idx {
						st.offset += dy
						for st.offset >= step && st.from < len(items)-1 {
							reorderSwap(items, st.from, st.from+1)
							if p.OnReorder != nil {
								p.OnReorder(st.from, st.from+1)
							}
							st.from++
							st.offset -= step
						}
						for st.offset <= -step && st.from > 0 {
							reorderSwap(items, st.from, st.from-1)
							if p.OnReorder != nil {
								p.OnReorder(st.from, st.from-1)
							}
							st.from--
							st.offset += step
						}
					}
				}
				if p.Render != nil {
					p.Render(c, items[idx], idx)
				}
			})
		}
	})

	// 本轮无人拖拽即复位，避免下一次按下沿用旧进度。
	if !anyHeld {
		st.active, st.from, st.offset = false, -1, 0
	}
	return col
}

// reorderSwap 把 s[from] 移动到最终落在 s[to]，中间元素顺移。仅相邻或合法区间生效。
func reorderSwap[T any](s []T, from, to int) {
	if from == to || from < 0 || to < 0 || from >= len(s) || to >= len(s) {
		return
	}
	moved := s[from]
	if from < to {
		// 元素左移填补 from，moved 落到 to。
		copy(s[from:], s[from+1:to+1])
	} else {
		// 元素右移腾出 to，moved 落到 to。
		copy(s[to+1:], s[to:from])
	}
	s[to] = moved
}
