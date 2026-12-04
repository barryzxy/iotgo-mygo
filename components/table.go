package components

// table.go 是 ui.Table 的薄外壳。
//
// 原生表格已经把虚拟行、列宽拖拽与换位、表头排序箭头、键盘导航、单元格选区
// 都做完了，颜色也直接读 c.Theme()（theme.Apply 把主题装好它就跟着走），
// 再包一层换肤只会让同一件事有两种写法。这里只补原生不管的三件事：
// 没有行时屏幕上说什么、按 token 的紧凑行高、以及把行号换成条目本身。
//
// 排序不在这里做：ui.Table 只记下用户点了哪一列，数据归宿主排，见 sort.go。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// TableProps 配置表格外壳，零值即可用（正常行高、空着不画提示、不在加载）。
type TableProps struct {
	// Size 是紧凑行高的尺寸档，只在 Dense 时用得到；零值 theme.SizeDefault。
	Size theme.Size
	// Dense 让每一行按 token 的行高排，日志、进程表、寄存器表这类要看
	// 几十上百行的表用得上。宿主自己设过 s.RowHeight 时以宿主为准。
	Dense bool
	// Empty 是没有行时画在表头下面的空态（图标 + 标题 + 说明 + 操作）。
	// 标题留空就什么都不画，只剩一张只有表头的空表。
	Empty EmptyProps
	// Loading 表示行还在路上：画转圈而不是「暂无数据」，免得用户以为是自己
	// 筛错了。已经有行时不画，让数据先出来。
	Loading bool
}

// Table 画一张 rows 的表格。cell 收到行号、列号和这一行的条目本身，宿主
// 就不必自己写 rows[row]——越界与被筛掉的行都少一处要小心。
//
// s 是宿主状态里的 ListState（选中、排序、列布局都存在它上面），传 nil 就
// 是一张不能选也不能排序的静态表。空态要占表头下面的全部空间，所以外壳
// 自己占满父容器：给它 Grow/Height 之前先想清楚外层是不是 Column。
func Table[T any](c *ui.Context, s *ui.ListState, columns []ui.TableColumn, rows []T, cell func(row, col int, item T), p TableProps) ui.Element {
	if s != nil && p.Dense && s.RowHeight == 0 {
		// 只补 token 给的默认值。宿主按内容算过行高（缩进、两行标题）时
		// 不该被外壳每帧盖掉一次。
		s.RowHeight = theme.Height(c, theme.ShapeRow, p.Size)
	}
	empty := len(rows) == 0
	// 有行时表格自己撑满：行数上千时它是虚拟的，需要一块确定的高度。
	// 只在画空态的那一帧改成贴着表头，让空态去占下面的地方。
	place := empty && (p.Loading || p.Empty.Title != "")
	col := ui.Column(c).Grow(1).MinHeight(0)
	col.Children(func() {
		tbl := ui.Table(c, s, columns, len(rows), func(row, col int) {
			cell(row, col, rows[row])
		})
		if place {
			tbl.Shrink(0)
			drawListPlaceholder(c, p.Empty, p.Loading)
		} else {
			tbl.Grow(1).MinHeight(0)
		}
	})
	return col
}

// drawListPlaceholder 是表格与列表共用的「这一片为什么是空的」。
// Loading 优先：数据在路上的时候说「暂无数据」是谎话。
func drawListPlaceholder(c *ui.Context, empty EmptyProps, loading bool) {
	if loading {
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Spinner(c)
		})
		return
	}
	if empty.Title == "" {
		return
	}
	Empty(c, empty)
}
