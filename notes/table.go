package notes

// 表格就地编辑：liubai 那一句「表格就地编辑，Tab 在单元格间移动」在这里的落点。在这之前
// 只能插进一张空表，之后全靠手打竖线——而点表、寄存器表、故障码表恰恰是这本笔记里最常写的东西。
//
// 表的边界仍然由 Blocks 说（BlockTable：头一行含竖线、第二行是 |---| 那一分隔行），这里只
// 往格子里看。同一件事有两份判定，下场是「Tab 说这是表，块手柄说那不是表」。
//
// 交出去的一律是字节区间而不是行列号：editor 的 Select 吃偏移，而把行列号换成偏移要再切一次
// 行——两次切分在 CRLF 与多字节字符上迟早错位，错位的现场是「跳到了隔壁那一格」。

import "strings"

// TableCell 是一张表里的一格。Row 与 Col 从 0 起（0 行是表头，对齐那一行不算格子），
// Start/End 是那一格文字在正文里的字节区间，首尾空格不算在内。
type TableCell struct {
	Row, Col   int
	Start, End int
}

// lineCells 切一行里的格子，返回每格在 line 内的字节区间。竖线前那个反斜杠是文字里的竖线
// （`a \| b` 是一格而不是两格），行首行尾那一对是边框，不圈出一格。
//
// 反斜杠自己也被转义（`a \\| b`）时这一版仍把那根竖线当文字：那是 LaTeX 里才常见的写法，为
// 它多绕一层会让更常见的 `a \| b` 更难读，而误切的后果只是多出一格，不丢字。
func lineCells(line string) [][2]int {
	var bars []int
	for i := 0; i < len(line); i++ {
		if line[i] != '|' {
			continue
		}
		if i > 0 && line[i-1] == '\\' {
			continue
		}
		bars = append(bars, i)
	}
	if len(bars) == 0 {
		return nil
	}
	trimmed := strings.TrimSpace(line)
	border := strings.HasPrefix(trimmed, "|")
	tail := strings.HasSuffix(trimmed, "|")
	out := make([][2]int, 0, len(bars)+1)
	for seg := 0; seg <= len(bars); seg++ {
		if seg == 0 && border {
			continue
		}
		if seg == len(bars) && tail {
			continue
		}
		start, end := 0, len(line)
		if seg > 0 {
			start = bars[seg-1] + 1
		}
		if seg < len(bars) {
			end = bars[seg]
		}
		for start < end && (line[start] == ' ' || line[start] == '\t') {
			start++
		}
		for end > start && (line[end-1] == ' ' || line[end-1] == '\t') {
			end--
		}
		out = append(out, [2]int{start, end})
	}
	return out
}

// lineAtOffset 是第 offset 字节落在第几行。行号与偏移都出自同一次 splitLines。
func lineAtOffset(lt lineTable, offset int) int {
	for i := 0; i < lt.count(); i++ {
		if offset <= lt.endOf(i) {
			return i
		}
	}
	return lt.count() - 1
}

// TableAt 找包含第 line 行的那张表，返回它的首末行号（含两端）。不认第二次表：一次按键
// 里切两回 Blocks 是这点开销的极限，为了省它把 blocks 传进每一层，接口就全是脚手架了。
func TableAt(body string, line int) (first, last int, ok bool) {
	b, has := BlockAt(Blocks(body), line)
	if !has || b.Kind != BlockTable {
		return 0, 0, false
	}
	return b.First, b.Last, true
}

// Cells 把那张表切成格子，供 Tab 在格间跳。对齐那一行不算格子；表里夹着的一行不像表格的
// 直接跳过——这里只读不写，跳过比报错有用（写的那一路见 readTable 的拒绝）。
func Cells(body string, first, last int) []TableCell {
	lt := splitLines(body)
	var out []TableCell
	row := 0
	for i := first; i <= last; i++ {
		raw := lt.at(i)
		if i == first+1 && tableSeparator(raw) {
			continue
		}
		spans := lineCells(raw)
		if len(spans) == 0 {
			continue
		}
		base := lt.startOf(i)
		for col, sp := range spans {
			out = append(out, TableCell{Row: row, Col: col, Start: base + sp[0], End: base + sp[1]})
		}
		row++
	}
	return out
}

// CellAfter 是 Tab 的那一跳：dir 为 +1 去下一格，-1 回上一格。光标在格子里、在竖线上还是在
// 那一行的空格上，都归到它左边那一格，所以接着往下（往上）跳一格总是说得通的。
//
// 走不出这张表时返回 false 而不是绕回第一格：最后一格上按 Tab 该补一行（那是 AddRowAfter
// 的事，由界面决定），绕回去会把人困在表里出不来。
func CellAfter(body string, offset, dir int) (TableCell, bool) {
	lt := splitLines(body)
	first, last, ok := TableAt(body, lineAtOffset(lt, offset))
	if !ok {
		return TableCell{}, false
	}
	cells := Cells(body, first, last)
	if len(cells) == 0 {
		return TableCell{}, false
	}
	at := -1
	for i, c := range cells {
		if c.Start > offset {
			break
		}
		at = i
	}
	if dir >= 0 {
		if at+1 >= len(cells) {
			return TableCell{}, false
		}
		return cells[at+1], true
	}
	if at < 0 {
		return TableCell{}, false
	}
	// 光标已经走进某一格里（不在那一格开头）时，往回跳先回到这一格的开头：Shift+Tab 的第二下
	// 才是上一格。这样在格子中间按 Shift+Tab 会整格选中，一次就能重写那一格。
	target := at - 1
	if offset > cells[at].Start {
		target = at
	}
	if target < 0 {
		return TableCell{}, false
	}
	return cells[target], true
}

// table 是一张摊开的表：行列文字、每列的对齐、表在正文里的字节区间，以及光标停在第几行
// 第几格（不在任何一格上时为 -1）。rows 第 0 行是表头，对齐那一行不在里面。
type table struct {
	rows  [][]string
	align []string
	start int
	end   int
	line  int
	col   int
}

// readTable 读出一张表并把光标定位到行列上。表里夹着一行不像表格的就返回 false：增删行列
// 是整块重排，那一行会在重排里被丢掉，而丢字比「这一版不动这张表」严重得多。
func readTable(body string, offset int) (table, bool) {
	lt := splitLines(body)
	line := lineAtOffset(lt, offset)
	first, last, ok := TableAt(body, line)
	if !ok {
		return table{}, false
	}
	var (
		rows  [][]string
		align []string
		lines []int
	)
	cols := 0
	for i := first; i <= last; i++ {
		raw := lt.at(i)
		// 对齐行只认表头下面那一处：往后再出现 |---| 就当它是数据，留着它比把它当成
		// 第二份对齐口径安全。
		if i == first+1 && tableSeparator(raw) {
			for _, sp := range lineCells(raw) {
				align = append(align, strings.TrimSpace(raw[sp[0]:sp[1]]))
			}
			continue
		}
		spans := lineCells(raw)
		if len(spans) == 0 {
			return table{}, false
		}
		one := make([]string, 0, len(spans))
		for _, sp := range spans {
			one = append(one, strings.TrimSpace(raw[sp[0]:sp[1]]))
		}
		if len(one) > cols {
			cols = len(one)
		}
		rows = append(rows, one)
		lines = append(lines, i)
	}
	if len(rows) == 0 || cols == 0 {
		return table{}, false
	}
	// 短的行补上空格子：GitHub 也是这么补的，而补齐之后每一行都有 cols 格，重排时不必
	// 再处处判越界。
	for i := range rows {
		for len(rows[i]) < cols {
			rows[i] = append(rows[i], "")
		}
	}
	for len(align) < cols {
		align = append(align, "---")
	}
	if len(align) > cols {
		align = align[:cols]
	}
	at, acol := -1, -1
	for n, ln := range lines {
		if ln != line {
			continue
		}
		at = n
		base := lt.startOf(ln)
		for k, sp := range lineCells(lt.at(ln)) {
			if offset <= base+sp[1] {
				acol = k
				break
			}
		}
		if acol < 0 {
			acol = len(lineCells(lt.at(ln))) - 1
		}
	}
	return table{rows: rows, align: align, start: lt.startOf(first), end: lt.endOf(last), line: at, col: acol}, true
}

// renderTable 把摊开的表排成同一个形状：每行都带首尾竖线，每格按这一列最宽的那一格补齐
// 空格（最少三格宽，让 |---| 看着像分隔行）。宽度按 rune 数算：中文格子里「温度」是两个字、
// 六个字节，按字节补齐会把那一列撑歪。
func renderTable(rows [][]string, align []string) string {
	cols := len(align)
	widths := make([]int, cols)
	for i := range widths {
		widths[i] = 3
	}
	measure := func(one []string) {
		for i, cell := range one {
			if i >= cols {
				break
			}
			if n := len([]rune(cell)); n > widths[i] {
				widths[i] = n
			}
		}
	}
	for _, one := range rows {
		measure(one)
	}
	// 对齐那一行也要量：写 | :---: | 的那一格是五个字符宽，只按数据补到三个的话
	// 下面排出来就成 :-: ——冒号还在，但看着不像居中了，等于偷偷改了人家的表。
	measure(align)
	line := func(cells []string) string {
		var b strings.Builder
		b.WriteByte('|')
		for i := 0; i < cols; i++ {
			b.WriteByte(' ')
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			b.WriteString(cell)
			for pad := len([]rune(cell)); pad < widths[i]; pad++ {
				b.WriteByte(' ')
			}
			b.WriteByte('|')
		}
		return b.String()
	}
	out := make([]string, 0, len(rows)+1)
	if len(rows) > 0 {
		out = append(out, line(rows[0]))
	}
	sep := make([]string, cols)
	for i, a := range align {
		// 冒号照原样留着，横杠跟着这一列的宽度走：只改宽度不改对齐，重排才只是排布上的事。
		left := strings.HasPrefix(a, ":")
		right := strings.HasSuffix(a, ":") && len(a) > 1
		n := widths[i]
		if left {
			n--
		}
		if right {
			n--
		}
		if n < 1 {
			n = 1
		}
		one := strings.Repeat("-", n)
		if left {
			one = ":" + one
		}
		if right {
			one = one + ":"
		}
		sep[i] = one
	}
	out = append(out, line(sep))
	for _, one := range rows[1:] {
		out = append(out, line(one))
	}
	return strings.Join(out, "\n")
}

// edit 把改好的表排成一次整块替换，并把光标放到 (caretRow, caretCol) 那一格的开头。
// 行号要在排好的文本里现算：数据行的第 n 行在文本里是第 n 行或第 n+1 行（表头之后插了
// 对齐那一行），拿旧正文的行号去指新文本会落到隔壁那一格。
func (t table) edit(rows [][]string, align []string, caretRow, caretCol int) BlockEdit {
	text := renderTable(rows, align)
	caret := 0
	lt := splitLines(text)
	n := caretRow
	if n > 0 {
		n++
	}
	if caretRow >= 0 && n < lt.count() {
		spans := lineCells(lt.at(n))
		if caretCol >= 0 && caretCol < len(spans) {
			caret = lt.startOf(n) + spans[caretCol][0]
		} else {
			caret = lt.startOf(n) + len(lt.at(n))
		}
	}
	return BlockEdit{Start: t.start, End: t.end, Text: text, Caret: t.start + caret}
}

// AddRowAfter 在光标那一行下面添一行空格子，光标落在新行的第一格——接着 Tab 就能一路填
// 下去，这正是「就地编辑」要省掉的那几次挪手。
func AddRowAfter(body string, offset int) (BlockEdit, bool) {
	t, ok := readTable(body, offset)
	if !ok || t.line < 0 {
		return BlockEdit{}, false
	}
	rows := make([][]string, 0, len(t.rows)+1)
	rows = append(rows, t.rows[:t.line+1]...)
	rows = append(rows, make([]string, len(t.align)))
	rows = append(rows, t.rows[t.line+1:]...)
	return t.edit(rows, t.align, t.line+1, 0), true
}

// AddColumnAfter 在光标那一列右边添一列空列，光标落在表头那一格：新列先有名字再有数，
// 顺序反了会写出一列没人知道是什么的数。
func AddColumnAfter(body string, offset int) (BlockEdit, bool) {
	t, ok := readTable(body, offset)
	if !ok || t.line < 0 || t.col < 0 {
		return BlockEdit{}, false
	}
	rows := make([][]string, 0, len(t.rows))
	for _, one := range t.rows {
		next := make([]string, 0, len(one)+1)
		next = append(next, one[:t.col+1]...)
		next = append(next, "")
		next = append(next, one[t.col+1:]...)
		rows = append(rows, next)
	}
	align := make([]string, 0, len(t.align)+1)
	align = append(align, t.align[:t.col+1]...)
	align = append(align, "---")
	align = append(align, t.align[t.col+1:]...)
	return t.edit(rows, align, 0, t.col+1), true
}

// DropRow 删掉光标那一行。表头那一行删不得：没了它，|---| 那行就悬在半空，GitHub 与
// 我们的 Blocks 都不再认它是表——那不是删一行，那是拆了一张表。
func DropRow(body string, offset int) (BlockEdit, bool) {
	t, ok := readTable(body, offset)
	if !ok || t.line <= 0 {
		return BlockEdit{}, false
	}
	rows := make([][]string, 0, len(t.rows)-1)
	rows = append(rows, t.rows[:t.line]...)
	rows = append(rows, t.rows[t.line+1:]...)
	caret := t.line - 1
	if caret >= len(rows) {
		caret = len(rows) - 1
	}
	return t.edit(rows, t.align, caret, t.col), true
}

// DropColumn 删掉光标那一列，只剩两列时不删：删完剩一列不叫表，叫一列列表。
func DropColumn(body string, offset int) (BlockEdit, bool) {
	t, ok := readTable(body, offset)
	if !ok || t.col < 0 || len(t.align) <= 2 {
		return BlockEdit{}, false
	}
	rows := make([][]string, 0, len(t.rows))
	align := make([]string, 0, len(t.align)-1)
	align = append(align, t.align[:t.col]...)
	align = append(align, t.align[t.col+1:]...)
	for _, one := range t.rows {
		next := make([]string, 0, len(one)-1)
		next = append(next, one[:t.col]...)
		next = append(next, one[t.col+1:]...)
		rows = append(rows, next)
	}
	caret := t.col
	if caret >= len(align) {
		caret = len(align) - 1
	}
	return t.edit(rows, align, t.line, caret), true
}

// TableColumns 是那张表有几列，给界面决定「删这一列」那颗要不要出现。
func TableColumns(body string, offset int) int {
	t, ok := readTable(body, offset)
	if !ok {
		return 0
	}
	return len(t.align)
}
