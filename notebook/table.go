package notebook

import (
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// noteTableTab 接住表格里的那一下 Tab：正常去下一格，Shift 那一下回上一格。返回它是否吞
// 掉了这一下；没吞就交回内核，让人在表外照常缩进。
func (nw *Window) noteTableTab(st *editor.State, shift bool) bool {
	if st == nil || st.Buffer == nil {
		return false
	}
	off := st.Cursor()
	// 斜杠菜单能用上的那一行里，Tab 是「收下这一项」（内核的 Tab 命令头一句就问 completing），
	// 跳格必须让路。判据直接用 slashStart：它与弹菜单那一处认的是同一条规矩，两处不会各自
	// 跑偏——自己再写一份「这一行是不是在过滤」就成了第二份口径。
	if _, filtering := nw.slashStart(st, off); filtering {
		return false
	}
	body := st.Buffer.String()
	dir := 1
	if shift {
		dir = -1
	}
	if cell, ok := notes.CellAfter(body, off, dir); ok {
		// 整格选中而不是把光标放到下一格开头：选中状态下直接打字就是重写那一格，这正是
		// 「就地」省下来的那几下删除。
		//
		// 选区锚点留在格尾、光标（Head）落在格首：Cursor() 取的是 Head，而 CellAfter 回跳
		// 时认的是「光标是否已经走进这一格」。把光标放到格尾的话，每一格都算走进去了，
		// Shift+Tab 会在原地反复选中同一格。
		st.Select(cell.End, cell.Start)
		nw.a.redraw()
		return true
	}
	// 回跳跳出表头之前那一格时不吞：让人接着按 Shift+Tab 得到内核的取消缩进，而不是卡在
	// 第一格里按不动。补行只在正向那一趟做。
	if shift {
		return false
	}
	// 最后一格上的 Tab 补一行：就地填表时手最不该动的那一下，就是「先出表、回车、再回表」。
	edit, ok := notes.AddRowAfter(body, off)
	if !ok {
		return false
	}
	return nw.blockApply(st, edit)
}

// tableOffset 给表格那几项定一个「以哪一格为准」的偏移：光标就在这张表里时用它，增删行列
// 动的正是光标那一行那一列。从行号槽点开菜单时人往往没把光标放进表里，那就认表头第一格。
func tableOffset(body string, b notes.Block, st *editor.State) int {
	if line := st.CursorPos().Line; line >= b.First && line <= b.Last {
		return st.Cursor()
	}
	start, _ := notes.BlockSpan(body, b)
	return start
}

// tableItems 是块菜单里那一组表格动作，只在这一块确实是表格时出现。
//
// 删不掉的那两项干脆不出现：表头删不得（没了它，|---| 那行就悬空，整张表不再被认成表），
// 只剩两列时也删不得（删完剩一列不叫表）。把做不得的事画在一列里、点了没反应，比不画它更
// 让人怀疑是不是自己按错了。
func (nw *Window) tableItems(m *ui.MenuParts, st *editor.State, body string, b notes.Block, row func(ui.Element, string, string) ui.Element) {
	off := tableOffset(body, b, st)
	rowEdit, _ := notes.AddRowAfter(body, off)
	row(m.Item(), "Add Row Below", "table-rows-split").OnClick(func() { nw.blockApply(st, rowEdit) })
	colEdit, _ := notes.AddColumnAfter(body, off)
	row(m.Item(), "Add Column Right", "table-columns-split").OnClick(func() { nw.blockApply(st, colEdit) })
	if dropEdit, can := notes.DropRow(body, off); can {
		del := row(m.Item(), "Delete Row", "delete")
		del.Style(style.Background(style.Palette.Danger.Alpha(0.10)), style.TextColor(style.Palette.Danger))
		del.OnClick(func() { nw.blockApply(st, dropEdit) })
	}
	if dropEdit, can := notes.DropColumn(body, off); can {
		del := row(m.Item(), "Delete Column", "delete")
		del.Style(style.Background(style.Palette.Danger.Alpha(0.10)), style.TextColor(style.Palette.Danger))
		del.OnClick(func() { nw.blockApply(st, dropEdit) })
	}
}
