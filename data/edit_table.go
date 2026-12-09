package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditTableOptions 用于配置 EditTable。
type EditTableOptions struct {
	// Edit 为就地编辑的无障碍文案；带列名与行号。
	Edit string
	// Height 限制行区高度；零则全部展开。
	Height float32
}

// EditTable 就地编辑单元格；at 为 -1,-1 表示空闲。
func EditTable(label string, cols []Column, rows [][]string, at *[2]int, o EditTableOptions) ui.Element {
	c := ui.Current()
	columns("EditTable", label, cols)
	if at == nil || at[0] < -1 || at[0] >= len(rows) || at[1] < -1 || at[1] >= len(cols) || (at[0] < 0) != (at[1] < 0) {
		panic(fmt.Sprintf("data: EditTable %q needs a cell in the table or -1, -1", label))
	}
	for _, r := range rows {
		if len(r) != len(cols) {
			panic(fmt.Sprintf("data: EditTable %q rows need a cell per column", label))
		}
	}
	def(&o.Edit, "Edit %s, row %d")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	// where 跟随字段双向同步：点开写入，
	// 宿主外设选中延迟一帧到达视图。
	where := host(at)
	// draft 初值为打开格文本，交给 signal；
	// 装配时写入只会报告，不会启动编辑。
	start := ""
	if at[0] >= 0 {
		start = rows[at[0]][at[1]]
	}
	draft := ui.NewSignal(start)
	// 打开格把文本复制到 draft；Escape 丢弃编辑不改行。
	ui.Watch(where.Get, func(v, was [2]int) {
		if v != was && v[0] >= 0 {
			draft.Set(rows[v[0]][v[1]])
		}
	})
	root.Children(func() {
		head(root, "EditTable", cols, nil, nil, nil)
		body(root, len(rows), o.Height, picks{}, func(i int) {
			line(hovered(nil), cols, nil, func(col int) {
				// 每格按 where 显示文本或编辑器；1.0 只装配一次，
				// 用绑定分支而非构建时判断。
				ui.Show(func() bool { return where.Get() == [2]int{i, col} }, func() {
					in := ui.TextInput(draft)
					in.Label(cols[col].Title)
					in.OnSubmit(func() {
						rows[i][col] = draft.Peek()
						where.Set([2]int{-1, -1})
						sound.Play(sound.Success)
						kit.Log("EditTable", "saved", "row", i, "column", col)
					})
					in.OnShortcut(0, ui.KeyEscape, func() {
						where.Set([2]int{-1, -1})
						// 退出编辑并丢弃修改。
						sound.Play(sound.Close)
						kit.Log("EditTable", "cancelled")
					})
					in.AutoFocus()
					in.Style(s.Width(s.Fill))
				}, func() {
					side := s.Start
					if cols[col].End {
						side = s.End
					}
					b := ui.ButtonBase().Label(fmt.Sprintf(o.Edit, cols[col].Title, i+1)).Style(s.Width(s.Fill), s.Justify(side), s.Padding(t.Space(1), 0), s.Radius(t.Radius/2))
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
					}, ui.Snappy).Get)).Children(func() {
						// 绘制时读行文本，保存后无需重建表即可见新值。
						ui.Text(func() string { return rows[i][col] }).Style(s.SingleLine(true))
					})
					kit.Click(b, sound.Open, func() {
						where.Set([2]int{i, col})
						kit.Log("EditTable", "editing", "row", i, "column", col)
					})
				})
			})
		})
	})
	return root
}
