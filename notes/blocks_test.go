package notes

import (
	"strings"
	"testing"
)

// 空行断开块，围栏之内不断。表格与分隔线各成一一块，因为它们没有「接着上一行写」的形态。
func TestBlocksSplits(t *testing.T) {
	body := "一段话。\n\n## 标题\n\n- 一项\n- 二项\n\n> 引用\n\n| 甲 | 乙 |\n| --- | --- |\n| 1 | 2 |\n\n---\n\n1. 有序\n2. 有序\n"
	blocks := Blocks(body)
	want := []BlockKind{BlockParagraph, BlockHeading, BlockList, BlockQuote, BlockTable, BlockDivider, BlockOrdered}
	if len(blocks) != len(want) {
		t.Fatalf("got %d blocks %v, want %d", len(blocks), kindsOf(blocks), len(want))
	}
	for i, k := range want {
		if blocks[i].Kind != k {
			t.Errorf("block %d is %d, want %d (%q)", i, blocks[i].Kind, k, blockText(body, blocks[i]))
		}
	}
	if blocks[1].HeadingLevel != 2 {
		t.Errorf("the heading is level %d, want 2", blocks[1].HeadingLevel)
	}
}

// 半截围栏必须一路吃到正文末尾，而且**接着打字不改变已识别块的起始行**：块起始一行
// 一停地跳，手柄会抖，「上移这块」就会搬错东西。
func TestBlocksUnclosedFenceIsStable(t *testing.T) {
	steps := []string{"前一段\n\n```", "前一段\n\n```go", "前一段\n\n```go\n", "前一段\n\n```go\nfmt.Println(1)\n"}
	var firstCode []int
	for _, body := range steps {
		blocks := Blocks(body)
		if len(blocks) != 2 {
			t.Fatalf("%q gave %d blocks, want the prose plus the fence", body, len(blocks))
		}
		if blocks[0].Kind != BlockParagraph || blocks[0].First != 0 {
			t.Errorf("%q: the prose block moved to %+v", body, blocks[0])
		}
		if blocks[1].Kind != BlockCode {
			t.Errorf("%q: the fence read as kind %d", body, blocks[1].Kind)
		}
		firstCode = append(firstCode, blocks[1].First)
	}
	for _, line := range firstCode {
		if line != 2 {
			t.Fatalf("the fence started at line %d across the typing steps %v", line, firstCode)
		}
	}
	// 闭合之后仍然是一块，不是「代码 + 一段散文」。
	blocks := Blocks(steps[len(steps)-1] + "```\n后一段\n")
	if len(blocks) != 3 || blocks[1].Kind != BlockCode || blocks[2].Kind != BlockParagraph {
		t.Errorf("after closing the fence: %v", kindsOf(blocks))
	}
}

// ~~~ 开、``` 收不算收尾（CommonMark 不认），否则后面整篇都不再出块。
func TestBlocksFenceMustMatchMarker(t *testing.T) {
	blocks := Blocks("~~~\nx\n```\ny\n~~~\n后一段\n")
	if len(blocks) != 2 || blocks[0].Kind != BlockCode || blocks[1].Kind != BlockParagraph {
		t.Fatalf("got %v, want one code block then one paragraph", kindsOf(blocks))
	}
	if blocks[0].Last != 4 {
		t.Errorf("the code block ended at line %d, want 4 (the closing ~~~)", blocks[0].Last)
	}
}

// 光标在空行上时不该有块：否则「点了个空处，却把隔壁那段搬走了」。
func TestBlockAtSkipsBlankLines(t *testing.T) {
	body := "第一段\n\n第二段\n"
	blocks := Blocks(body)
	if _, ok := BlockAt(blocks, 1); ok {
		t.Error("a blank line belongs to a block")
	}
	b, ok := BlockAt(blocks, 2)
	if !ok || b.Kind != BlockParagraph || b.First != 2 {
		t.Errorf("line 2 gave %+v (ok=%v)", b, ok)
	}
	if _, ok := BlockAt(blocks, 99); ok {
		t.Error("a line past the end resolved to a block")
	}
}

// BlockSpan 不含行尾换行：含了的话「上移最后一块」会把后面的空行一起搬走，块的边界
// 挪一位，下一次点手柄时它已经不是那块了。
func TestBlockSpanExcludesNewline(t *testing.T) {
	body := "甲\n乙\n\n丙\n"
	blocks := Blocks(body)
	start, end := BlockSpan(body, blocks[0])
	if got := body[start:end]; got != "甲\n乙" {
		t.Errorf("span = %q, want 甲\\n乙 with no trailing newline", got)
	}
	// 选区末尾正好停在换行之前，MoveLinesUp 搬的是这两行而不是三行。
	if body[end] != '\n' {
		t.Errorf("the byte after the span is %q, want a newline", body[end])
	}
}

// 来回转换必须无损：段落→任务列表→段落，文字一个字都不能丢，前缀也不能留渣。
// 「变成列表再变回来，行首多了个 - 」是这一类功能最典型的坏法。
func TestConvertBlockRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		kind BlockKind
	}{
		{"标题", BlockHeading},
		{"引用", BlockQuote},
		{"无序", BlockList},
		{"有序", BlockOrdered},
		{"任务", BlockTask},
		{"代码", BlockCode},
	}
	for _, tc := range cases {
		body := "第一行\n第二行\n\n隔壁段\n"
		blocks := Blocks(body)
		got, caret := ConvertBlock(body, blocks[0], tc.kind, 3, 3)
		back, _ := ConvertBlock(got, Blocks(got)[0], BlockParagraph, 0, caret)
		if !strings.HasPrefix(back, "第一行\n第二行") {
			t.Errorf("%v 转出去再转回来成了 %q", tc.name, back)
		}
		if back != body {
			t.Errorf("%v round trip changed the text: %q", tc.name, back)
		}
	}
}

// 光标必须跟着装饰挪：段落变引用时每行前面多了 "> "，光标停在箭头里的话下一次按键
// 就把箭头删掉了——那是「我只是换了格式，为什么字没打进去」的源头。
func TestConvertBlockKeepsCaretInText(t *testing.T) {
	body := "abcdef\n"
	b := Blocks(body)[0]
	// 停在第 3 个字节之前。
	next, caret := ConvertBlock(body, b, BlockQuote, 0, 3)
	if next != "> abcdef\n" {
		t.Fatalf("converted to %q", next)
	}
	if caret != 5 || next[caret] != 'd' {
		t.Errorf("caret = %d (%q around it), want it right before the d", caret, around(next, caret))
	}
	// 再变回段落要回到原位。
	if _, back := ConvertBlock(next, Blocks(next)[0], BlockParagraph, 0, caret); back != 3 {
		t.Errorf("after turning back the caret is %d, want 3", back)
	}
	// 转成代码：光标要落在围栏之后的文字里，不是落在 ``` 里。
	fenced, caret := ConvertBlock(body, b, BlockCode, 0, 3)
	if fenced != "```\nabcdef\n```\n" {
		t.Fatalf("fenced to %q", fenced)
	}
	if caret != 7 || fenced[caret] != 'd' {
		t.Errorf("caret = %d, want it before the d inside the fence (%q)", caret, around(fenced, caret))
	}
	// 有序列表重新编号：每项前缀都是「序号. 」。
	multi := "一\n二\n三\n"
	list, _ := ConvertBlock(multi, Blocks(multi)[0], BlockOrdered, 0, 0)
	for i, line := range strings.Split(list, "\n") {
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, itoa(i+1)+". ") {
			t.Errorf("line %d of the ordered list is %q", i+1, line)
		}
	}
}

// 块中间那几行的光标也要算准：两行转引用后停在第二行里，得算上它前面那一行加上
// 两个"> "的字节数。
func TestConvertBlockCaretOnLaterLine(t *testing.T) {
	body := "one two\nthree\n"
	blocks := Blocks(body)
	// 字节 10：第一行 9 个字符加换行是 9，所以 10 是第二行的 'r'。
	next, caret := ConvertBlock(body, blocks[0], BlockQuote, 0, 10)
	if next != "> one two\n> three\n" {
		t.Fatalf("got %q", next)
	}
	// 第二行在新文里从 11 起，"> " 占 12、13，所以 'r' 在 14。
	if caret != 14 || next[caret] != 'r' {
		t.Errorf("caret = %d, want 14 pointing at the r (%q)", caret, around(next, caret))
	}
}

// 表格与分隔线只能插入不能「变出来」：一段散文变成表格要么整段塞进一个单元格，要么
// 丢文字，两种都不如老实拒绝。
func TestConvertBlockRefusesTablesAndDividers(t *testing.T) {
	body := "一段话\n"
	b := Blocks(body)[0]
	if got, _ := ConvertBlock(body, b, BlockTable, 0, 3); got != body {
		t.Errorf("a paragraph turned into %q, want it refused", got)
	}
	if got, _ := ConvertBlock(body, b, BlockDivider, 0, 3); got != body {
		t.Errorf("a paragraph turned into %q, want it refused", got)
	}
	table := "| 甲 | 乙 |\n| --- | --- |\n| 1 | 2 |\n"
	tb := Blocks(table)[0]
	if got, _ := ConvertBlock(table, tb, BlockParagraph, 0, 0); got != table {
		t.Errorf("a table was rewritten to %q, want it left alone", got)
	}
	if CanConvert(BlockTable) || CanConvert(BlockDivider) {
		t.Error("CanConvert claims a table can be turned into")
	}
}

// 标题级别要在 1..6 里夹住：菜单传歪了也不该写出 ####### 那种没人认领的一行。
func TestConvertBlockClampsHeadingLevel(t *testing.T) {
	body := "一段话\n"
	b := Blocks(body)[0]
	if got, _ := ConvertBlock(body, b, BlockHeading, 9, 0); got != "###### 一段话\n" {
		t.Errorf("level 9 gave %q", got)
	}
	if got, _ := ConvertBlock(body, b, BlockHeading, 0, 0); got != "# 一段话\n" {
		t.Errorf("level 0 gave %q", got)
	}
	// 已经是标题时换级别：从二级变四级要真的换成 ####，不是什么都不动。
	h := "## 标题\n"
	if got, _ := ConvertBlock(h, Blocks(h)[0], BlockHeading, 4, 0); got != "#### 标题\n" {
		t.Errorf("a level change on a heading gave %q", got)
	}
}

// 大纲要跳过围栏里的 #（脚本注释），行号还要与 Blocks/HitLines 同一口径（都 0 起），
// 否则「点大纲跳到那一行」会跳到上一行——这是这一片最容易坏又最难自查的错位。
func TestOutlineSkipsFenceAndAgreesOnLines(t *testing.T) {
	body := "# 甲\n\n```\n# 这是脚本注释\n```\n\n### 丙\n"
	items := Outline(body)
	if len(items) != 2 {
		t.Fatalf("outline = %+v, want the two real headings", items)
	}
	if items[0].Text != "甲" || items[0].Line != 0 || items[0].Level != 1 {
		t.Errorf("first item = %+v", items[0])
	}
	if items[1].Text != "丙" || items[1].Line != 6 || items[1].Level != 3 {
		t.Errorf("second item = %+v, want line 6", items[1])
	}
	if items[1].Slug != "丙" {
		t.Errorf("slug = %q", items[1].Slug)
	}
	// 同一个行号拿去问 Blocks 必须落在那块标题上（口径不一致就表现为跳一行偏一位）。
	blocks := Blocks(body)
	b, ok := BlockAt(blocks, items[1].Line)
	if !ok || b.Kind != BlockHeading || b.First != items[1].Line {
		t.Errorf("Blocks says line %d is %+v (ok=%v)", items[1].Line, b, ok)
	}
}

// 树的层级是「比父深一层」，不是标题级别本身：正文里少写一级 #，目录上不该空出一层谁也不指的
// 缩进。Path 带同级序号，两个同名标题才不会被一把钥匙一起折掉。Branch 只给真有下属的那一行——
// 叶子挂一颗按得动的三角，是承诺了一件它做不到的事。
func TestOutlineTreeDepthBranchAndPaths(t *testing.T) {
	list := OutlineTree(Outline("# 甲\n\n### 丙\n\n## 甲\n"))
	if len(list) != 3 {
		t.Fatalf("tree = %+v, want three rows", list)
	}
	if list[0].Depth != 0 || !list[0].Branch {
		t.Errorf("first = %+v, want a depth 0 row with a subtree", list[0])
	}
	if list[1].Depth != 1 {
		t.Errorf("an h3 under a h1 sat at depth %d, want 1: 跳一级只缩一层", list[1].Depth)
	}
	if list[1].Branch {
		t.Errorf("the last heading is a leaf but is marked a branch")
	}
	if list[2].Depth != 1 || list[2].Path == list[0].Path {
		t.Errorf("the second 甲 = %+v, want depth 1 under 甲 with its own path", list[2])
	}
}

// 折叠只收子孙：被折的那一节自己留在目录上——三角画在它那一行，连自己都藏起来就没有地方
// 再展开了；跟在它后面的同级一节也不该跟着消失。
func TestCollapseOutlineHidesOnlyDescendants(t *testing.T) {
	list := OutlineTree(Outline("# 甲\n\n## 乙\n\n### 丙\n\n## 丁\n"))
	if len(list) != 4 {
		t.Fatalf("tree = %+v, want four rows", list)
	}
	got := CollapseOutline(list, map[string]bool{list[1].Path: true})
	if len(got) != 3 {
		t.Fatalf("collapsed = %+v, want 丙 gone and the rest kept", got)
	}
	for i, want := range []string{"甲", "乙", "丁"} {
		if got[i].Item.Text != want {
			t.Errorf("row %d after collapsing = %q, want %q", i, got[i].Item.Text, want)
		}
	}
	// 折一颗叶子：它没有子孙可收，目录该原样不动，而不是把后面那一节一起带走。
	kept := CollapseOutline(list, map[string]bool{list[2].Path: true})
	if len(kept) != len(list) {
		t.Errorf("folding a leaf left %+v, want all %d rows", kept, len(list))
	}
}

// Slug 与 markdown 那一份同源：空行变 -，标点丢掉，字母转小写。
func TestSlugMatchesMarkdown(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Hello World", "hello-world"},
		{"网关 配置!", "网关-配置"},
		{"  两端空白  ", "两端空白"},
		{"a_b-c 1", "a_b-c-1"},
	} {
		if got := Slug(tc.in); got != tc.want {
			t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 命中行 0 起（与 editor.Pos.Line 同口径），多词取并集，顺序自上而下。
func TestHitLines(t *testing.T) {
	body := "网关在 A\n没有\n网关在 B\n别的"
	got := HitLines("网关", body)
	if len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("hits = %v, want [0 2]", got)
	}
	if got := HitLines("别的|没有", body); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Errorf("union hits = %v, want [1 3]", got)
	}
	if got := HitLines("  ", body); got != nil {
		t.Errorf("a blank query gave %v, want none", got)
	}
	// 命中的那一行要能被 BlockAt 找到：搜「跳到那一行」时两边说的是同一个数。
	blocks := Blocks(body)
	if _, ok := BlockAt(blocks, got[0]); !ok {
		t.Errorf("hit line %d is not inside any block", got[0])
	}
	// 与 Matches 用同一份词：列表里能看到那一篇，点进去就得看得到命中。
	if !Matches("别的|没有", "标题", body, nil) {
		t.Error("Matches and HitLines disagree about the query")
	}
}

// 任务项与勾掉的都要认，而普通一行不是。
func TestBlocksTaskKind(t *testing.T) {
	blocks := Blocks("- [ ] 未勾\n- [x] 已勾\n")
	if len(blocks) != 1 || blocks[0].Kind != BlockTask {
		t.Fatalf("got %v, want one task list", kindsOf(blocks))
	}
	if got := Blocks("- 普通\n")[0].Kind; got != BlockList {
		t.Errorf("a plain bullet read as kind %d", got)
	}
	// [[]] 这种缺字的不算任务项，也不该 panic（长度检查曾差一个字符）。
	if !isTaskItem("- [ ] x") || isTaskItem("- [] x") || isTaskItem("- [ ]") {
		t.Error("the task checkbox test accepts junk")
	}
	if got := Blocks("#tag 不是标题\n")[0].Kind; got != BlockParagraph {
		t.Errorf("#tag read as kind %d", got)
	}
}

// 带冒号的对齐行也是对齐行。曾经先剥冒号再去空格，" :---: " 两头是空格剥不动，于是
// GitHub 那种居中的表不被认成表——块手柄与 Tab 跳格会一起从这张表上消失。
func TestBlocksTableWithAlignedSeparator(t *testing.T) {
	blocks := Blocks("| 名字 | 值 |\n| :---: | --- |\n| 温度 | 23 |\n")
	if len(blocks) != 1 || blocks[0].Kind != BlockTable {
		t.Fatalf("got %v, want one table", kindsOf(blocks))
	}
	// 只剩两个竖线夹着的冒号也算：那是 | :-: | 的写法。
	if !tableSeparator("|:-:|---|") || !tableSeparator("| :--- | :---: |") {
		t.Error("a colon-padded separator row was not read as a separator")
	}
}

// 上移一块是一次就越过隔壁那一块，而不是与中间那个空行对调（editor.MoveLinesUp 给的
// 正是后者）；光标要跟着那块走，否则下一次再按就把它当第二下用了。
func TestMoveBlockSwapsWholeBlocks(t *testing.T) {
	body := "第一段\n\n第二段\n\n第三段\n"
	blocks := Blocks(body)
	third := blocks[2]
	edit, ok := MoveBlock(blocks, body, third, true)
	if !ok {
		t.Fatal("the third block has a neighbour above it")
	}
	got := body[:edit.Start] + edit.Text + body[edit.End:]
	if want := "第一段\n\n第三段\n\n第二段\n"; got != want {
		t.Fatalf("move up gave %q, want %q", got, want)
	}
	if edit.Caret != len("第一段\n\n") {
		t.Errorf("caret = %d, want the start of the moved block", edit.Caret)
	}
	// 已经是最上一块就没有可换的，不能把空行当成邻块搬走。
	if _, ok := MoveBlock(blocks, body, blocks[0], true); ok {
		t.Error("the first block moved up past nothing")
	}
	if _, ok := MoveBlock(blocks, body, third, false); ok {
		t.Error("the last block moved down past nothing")
	}
	// 围栏里那几行是一块：换它时整段一起走，不能把 ``` 留在原地。
	code := "标题\n\n```\n一条命令\n```\n\n结尾\n"
	cb := Blocks(code)
	ce, ok := MoveBlock(cb, code, cb[1], true)
	if !ok {
		t.Fatal("the fence has a heading above it")
	}
	if got := code[:ce.Start] + ce.Text + code[ce.End:]; got != "```\n一条命令\n```\n\n标题\n\n结尾\n" {
		t.Errorf("moving the fence gave %q", got)
	}
}

// 复制一块要在它下面另起一块，而不是把文字接在同一行尾巴上（那会变成一段）。
func TestDuplicateBlockAppendsACopy(t *testing.T) {
	body := "第一段\n\n第二段\n"
	blocks := Blocks(body)
	edit, ok := DuplicateBlock(blocks, body, blocks[0])
	if !ok {
		t.Fatal("duplicating the first block failed")
	}
	got := body[:edit.Start] + edit.Text + body[edit.End:]
	if want := "第一段\n\n第一段\n\n第二段\n"; got != want {
		t.Fatalf("duplicate gave %q, want %q", got, want)
	}
	if edit.Caret != len("第一段\n\n") {
		t.Errorf("caret = %d, want the start of the copy", edit.Caret)
	}
	// 最后一块后面没有空行，复制完仍然是一段一块。
	last := blocks[len(blocks)-1]
	le, ok := DuplicateBlock(blocks, body, last)
	if !ok {
		t.Fatal("duplicating the last block failed")
	}
	if got := body[:le.Start] + le.Text + body[le.End:]; got != "第一段\n\n第二段\n\n第二段\n" {
		t.Errorf("duplicating the last block gave %q", got)
	}
}

// 删一块要连带它后面那个空行：只删文字会把两个空行留在那里，删上几次正文就成了一片空白。
func TestDeleteBlockTakesItsBlankLine(t *testing.T) {
	body := "第一段\n\n第二段\n\n第三段\n"
	blocks := Blocks(body)
	edit, ok := DeleteBlock(blocks, body, blocks[1])
	if !ok {
		t.Fatal("deleting the middle block failed")
	}
	got := body[:edit.Start] + edit.Text + body[edit.End:]
	if want := "第一段\n\n第三段\n"; got != want {
		t.Fatalf("delete gave %q, want %q", got, want)
	}
	// 最后一块后面没有空行，就吃它前面那一个。
	last := blocks[len(blocks)-1]
	le, ok := DeleteBlock(blocks, body, last)
	if !ok {
		t.Fatal("deleting the last block failed")
	}
	if got := body[:le.Start] + le.Text + body[le.End:]; got != "第一段\n\n第二段\n" {
		t.Errorf("deleting the last block gave %q", got)
	}
	// 只有两块时删掉任何一块都得留下另一块与一个换行，不能留下两行空白。
	two := Blocks("甲\n\n乙\n")
	for _, b := range two {
		de, ok := DeleteBlock(two, "甲\n\n乙\n", b)
		if !ok {
			t.Fatalf("deleting %+v failed", b)
		}
		if got := ("甲\n\n乙\n")[:de.Start] + de.Text + ("甲\n\n乙\n")[de.End:]; got != "甲\n" && got != "乙\n" {
			t.Errorf("deleting %+v gave %q", b, got)
		}
	}
}

// 标题自成一块见 heading_block_test.go：那一条守的是切块与列大纲共用同一个判据。

func kindsOf(blocks []Block) []BlockKind {
	out := make([]BlockKind, len(blocks))
	for i, b := range blocks {
		out[i] = b.Kind
	}
	return out
}

func blockText(body string, b Block) string {
	start, end := BlockSpan(body, b)
	return body[start:end]
}

func around(text string, at int) string {
	lo, hi := at-2, at+2
	if lo < 0 {
		lo = 0
	}
	if hi > len(text) {
		hi = len(text)
	}
	return text[lo:hi]
}
