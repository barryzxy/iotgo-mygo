package notes

import (
	"strings"
	"testing"
)

// 一张常写的点表：三列两行数据，前后各有一段散文，用来试「表外不许动」。
const tableSample = "开机记录\n\n| 名字 | 地址 | 值 |\n| --- | --- | --- |\n| 温度 | 40001 | 23 |\n| 湿度 | 40002 | 55 |\n\n完\n"

func cellText(body string, c TableCell) string { return body[c.Start:c.End] }

// Tab 一格一格走到表尾：顺序是行优先，最后一格说走不出去（补一行是界面的事）；光标在表外
// 时一格也不跳。
func TestCellAfterWalksCells(t *testing.T) {
	body := tableSample
	at := strings.Index(body, "名字")
	var got []string
	for i := 0; i < 12; i++ {
		c, ok := CellAfter(body, at, 1)
		if !ok {
			break
		}
		got = append(got, cellText(body, c))
		at = c.Start
	}
	if want := []string{"地址", "值", "温度", "40001", "23", "湿度", "40002", "55"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("Tab walked %v, want %v", got, want)
	}
	if _, ok := CellAfter(body, strings.Index(body, "55"), 1); ok {
		t.Error("Tab walked past the last cell instead of stopping")
	}
	if _, ok := CellAfter(body, strings.Index(body, "开机记录"), 1); ok {
		t.Error("Tab moved the caret while it was in a paragraph")
	}
	// 往回跳：在格子中间先回到本格开头，第二下才到上一格——一下就把整格选中，删了就能重写。
	mid := strings.Index(body, "40001") + 2
	back, ok := CellAfter(body, mid, -1)
	if !ok || cellText(body, back) != "40001" {
		t.Fatalf("Shift+Tab from the middle of a cell landed on %q", cellText(body, back))
	}
	prev, ok := CellAfter(body, back.Start, -1)
	if !ok || cellText(body, prev) != "温度" {
		t.Fatalf("Shift+Tab from a cell start landed on %q", cellText(body, prev))
	}
}

// 一格里的竖线要写得出来：a \| b 是一格而不是两格；行首行尾那对边框不圈出空格子。
func TestCellsKeepEscapedBarsAndBorders(t *testing.T) {
	body := "| 名字 | 表达式 |\n| --- | --- |\n| 状态 | 1 \\| 0 |\n"
	first, last, ok := TableAt(body, 0)
	if !ok || first != 0 || last != 2 {
		t.Fatalf("the table is not the block it should be: %d..%d (%v)", first, last, ok)
	}
	cells := Cells(body, first, last)
	if len(cells) != 4 {
		t.Fatalf("the table has %d cells, want 4: %q", len(cells), body)
	}
	if got := cellText(body, cells[3]); got != `1 \| 0` {
		t.Errorf("the escaped bar split the cell: %q", got)
	}
	if cells[3].Row != 1 || cells[3].Col != 1 {
		t.Errorf("the last cell is at %d,%d, want 1,1", cells[3].Row, cells[3].Col)
	}
	// 对齐那一行不算格子，所以表头是第 0 行而不是第 1 行。
	if cells[0].Row != 0 || cells[2].Row != 1 {
		t.Errorf("rows counted the separator line: %d then %d", cells[0].Row, cells[2].Row)
	}
}

// 添一行：列数与表头齐平、新行是空的、原有文字一格不动，光标落在新行的第一格。
func TestAddRowAfterPadsTheNewRow(t *testing.T) {
	body := tableSample
	ce, ok := AddRowAfter(body, strings.Index(body, "40002"))
	if !ok {
		t.Fatal("the row was not added")
	}
	lines := strings.Split(ce.Text, "\n")
	if len(lines) != 5 {
		t.Fatalf("the table is %d lines, want 5:\n%s", len(lines), ce.Text)
	}
	for i, one := range lines {
		if n := len(lineCells(one)); n != 3 {
			t.Errorf("line %d has %d cells, want 3: %q", i, n, one)
		}
	}
	for _, c := range lineCells(lines[4]) {
		if strings.TrimSpace(lines[4][c[0]:c[1]]) != "" {
			t.Errorf("the new row is not empty: %q", lines[4])
		}
	}
	if !strings.Contains(ce.Text, "湿度") || !strings.Contains(ce.Text, "40002") {
		t.Errorf("existing cells were lost:\n%s", ce.Text)
	}
	// 光标落在最后一行第一格的开头：整块替换后偏移要重新算，算错就是「填到了上一行」。
	if got, want := ce.Caret-ce.Start, strings.Index(ce.Text, lines[4])+lineCells(lines[4])[0][0]; got != want {
		t.Errorf("the caret is at %d, want the new row's first cell at %d", got, want)
	}
	// 整块替换只吃那张表：前后两段散文一个字都不该动。
	if body[:ce.Start] != tableSample[:strings.Index(tableSample, "| 名字")] || !strings.HasSuffix(body[ce.End:], "完\n") {
		t.Errorf("the edit reached outside the table: %d..%d", ce.Start, ce.End)
	}
}

// 添一列：每行都多出一格，对齐行加长，带冒号的那一列仍然居中——重排只该动排布。
func TestAddColumnAfterKeepsAlign(t *testing.T) {
	body := "| 名字 | 值 |\n| :---: | --- |\n| 温度 | 23 |\n"
	ce, ok := AddColumnAfter(body, strings.Index(body, "值"))
	if !ok {
		t.Fatal("the column was not added")
	}
	lines := strings.Split(ce.Text, "\n")
	if len(lines) != 3 {
		t.Fatalf("the table is %d lines, want 3:\n%s", len(lines), ce.Text)
	}
	for i, one := range lines {
		if n := len(lineCells(one)); n != 3 {
			t.Errorf("line %d has %d cells, want 3: %q", i, n, one)
		}
	}
	sep := make([]string, 0, 3)
	for _, c := range lineCells(lines[1]) {
		sep = append(sep, lines[1][c[0]:c[1]])
	}
	if strings.Join(sep, ",") != ":---:,---,---" {
		t.Errorf("the alignment row reads %v, the centre column should have kept its colons", sep)
	}
	// 光标落在表头那一格（新列的第一格）：新列先有名字再有数。
	header := lineCells(lines[0])
	if got, want := ce.Caret-ce.Start, header[len(header)-1][0]; got != want {
		t.Errorf("the caret is at %d, want the header's last cell at %d", got, want)
	}
}

// 删行不许删表头，只剩两列时不许删列：那两下删完就不是表了，等于把表拆了。
func TestDropRefusesToBreakTheTable(t *testing.T) {
	if _, ok := DropRow(tableSample, strings.Index(tableSample, "名字")); ok {
		t.Error("the header row was dropped")
	}
	narrow := "| 名字 | 值 |\n| --- | --- |\n| 温度 | 23 |\n"
	if _, ok := DropColumn(narrow, strings.Index(narrow, "值")); ok {
		t.Error("a two-column table lost a column")
	}
	// 三列时删得掉，删完每行仍等长，光标停在还在的那一格上。
	ce, ok := DropColumn(tableSample, strings.Index(tableSample, "40001"))
	if !ok {
		t.Fatal("a three-column table refused to lose one")
	}
	if strings.Contains(ce.Text, "地址") || strings.Contains(ce.Text, "40002") {
		t.Errorf("the column is still there:\n%s", ce.Text)
	}
	lines := strings.Split(ce.Text, "\n")
	for i, one := range lines {
		if n := len(lineCells(one)); n != 2 {
			t.Errorf("line %d has %d cells, want 2: %q", i, n, one)
		}
	}
	if !strings.HasSuffix(tableSample[:ce.Start], "开机记录\n\n") || !strings.HasPrefix(tableSample[ce.End:], "\n\n完") {
		t.Errorf("the edit reached outside the table: %d..%d", ce.Start, ce.End)
	}
}

// 表里夹着一行没有竖线的（有人把长格子换行写了），四个操作一律不动它：整块重排会把那一行
// 丢掉，而丢字比「这一版不帮你排」严重得多。
func TestTableOpsLeaveOddTablesAlone(t *testing.T) {
	body := "| 名字 | 值 |\n| --- | --- |\n| 温度 | 23 |\n 这一格写不下换了行\n"
	at := strings.Index(body, "23")
	if _, ok := AddRowAfter(body, at); ok {
		t.Error("AddRowAfter would drop the stray line")
	}
	if _, ok := AddColumnAfter(body, at); ok {
		t.Error("AddColumnAfter would drop the stray line")
	}
	if _, ok := DropRow(body, at); ok {
		t.Error("DropRow would drop the stray line")
	}
	if _, ok := DropColumn(body, at); ok {
		t.Error("DropColumn would drop the stray line")
	}
}

// 补空格按字不按字节：中文列里「温度」两个字与「40001」五个字符要落在同一列上，否则每
// 一行的竖线各在各处，表格在源里就散了。
func TestRenderTablePadsByRunes(t *testing.T) {
	// 添一列会重排整张表，正好拿来看列宽。
	ce, ok := AddColumnAfter(tableSample, strings.Index(tableSample, "名字"))
	if !ok {
		t.Fatal("the column was not added")
	}
	lines := strings.Split(ce.Text, "\n")
	for i := 1; i < len(lines); i++ {
		if len([]rune(lines[i])) != len([]rune(lines[0])) {
			t.Fatalf("line %d disagrees with the header:\n%s", i, ce.Text)
		}
	}
}

// 表格操作认光标所在的偏移而不是行号：界面只拿得到 editor 的 Cursor()。表头之外那几段散文
// 上问列数，答案是「不在表里」的 0。
func TestTableColumnsOutsideTables(t *testing.T) {
	if got := TableColumns(tableSample, strings.Index(tableSample, "名字")); got != 3 {
		t.Errorf("the sample has %d columns, want 3", got)
	}
	if got := TableColumns(tableSample, strings.Index(tableSample, "完")); got != 0 {
		t.Errorf("a paragraph reported %d columns", got)
	}
}
