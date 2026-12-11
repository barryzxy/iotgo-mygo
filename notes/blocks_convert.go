package notes

// 块：正文里被空行分开的那一段连续内容，是「拖动一段」「把这段变成列表」操作的最小
// 单位。liubai 的块手柄干的就是这个层级的事。
//
// 为什么不借 markdown 的 parser.Document 来切：要的是**行区间**，而且必须在人打字的
// 中途保持稳定——半截的围栏、刚敲了一个 # 的标题、只写了一列的表格，parser 会在那
// 些地方把块重新归类，于是块起始行每敲一个字就跳一下，手柄会抖。这里自己切，规则只有
// 一条「空行断开，围栏之内不断」，跳不起来。
//
// 一个副作用要说清：松散列表（项与项之间有空行）会被切成一项一块，而不是整个列表一块。
// 这对手柄反而更好用——人拖的通常就是那一项。

import (
	"strings"
)

// CanConvert 说这一种能不能被「变成」。表格与分隔线只能新插入，不能从一段文字变出来：
// 一段散文变成表格要么把整段塞进一个单元格（看不出意义），要么丢掉文字（数据损失），
// 两种都不如老实拒绝，让斜杠菜单去插入一个空表格骨架。
func CanConvert(kind BlockKind) bool {
	switch kind {
	case BlockParagraph, BlockHeading, BlockList, BlockOrdered, BlockTask, BlockQuote, BlockCode:
		return true
	}
	return false
}

// ConvertBlock 把第 b 那一块变成 kind（标题时 level 是几级），返回新正文与挪好的光标。
//
// 光标必须跟着挪：变成引用时每行前面多了 "> "，不挪的话光标会停在引用的箭头里，而下
// 一次按键就把箭头删掉了——那是「我只是换了个格式，为什么字没打进去」这种最难复现的
// 抱怨的源头。做法是把旧行去掉装饰得到裸文字，记住每个字符在裸文字里的位置，再按新装饰
// 的长度放回去，所以来回转换（段落→标题→段落）光标回得来。
//
// b 的 Kind 与 First/Last 必须出自同一次 Blocks：调用方改了正文就得重算，否则行号对
// 不上新的 body，切的是隔壁那一段。
func ConvertBlock(body string, b Block, kind BlockKind, level, caret int) (string, int) {
	if !CanConvert(b.Kind) || !CanConvert(kind) || b.Kind == kind && kind != BlockHeading {
		return body, caret
	}
	lt := splitLines(body)
	if b.First < 0 || b.Last >= lt.count() || b.Last < b.First {
		return body, caret
	}
	oldLines := lt.slice(b.First, b.Last)
	if len(oldLines) == 0 {
		return body, caret
	}
	raw, stripAt, stripLead := stripBlock(oldLines, b.Kind, b.HeadingLevel)
	// level 只在变标题时有意义，而且用的是传进来的那一级：从二级变成四级与从段落变成
	// 四级要走同一条路，否则菜单上点「四级标题」对一篇已经是标题的笔记会什么都不发生。
	level = clampLevel(level)
	newLines, applyAt, applyLead := decorateBlock(raw, kind, level)

	start, end := lt.startOf(b.First), lt.endOf(b.Last)
	// 行尾跟着原文走：别人的 .md 可能是 CRLF 写的（记事本、网盘同步），按 \n 拼回去会
	// 把那一段的行尾改掉，在 git diff 里表现为整块全变——人只是点了个「变成引用」。
	newBlock := strings.Join(newLines, eolOf(body))
	next := body[:start] + newBlock + body[end:]

	// 光标落点：先折算到裸文字里的那一行第几个字，再按新装饰放回去。折算不回去的
	// （光标原本在被删掉的围栏行上）放到新块开头。
	if caret < start {
		return next, caret
	}
	if caret > end {
		return next, caret + len(newBlock) - (end - start)
	}
	rel := caret - start
	oldLine, col := offsetLine(oldLines, rel)
	if rawIdx := stripAt[oldLine]; oldLine >= 0 && oldLine < len(stripAt) && rawIdx >= 0 && rawIdx < len(applyAt) {
		newLine := applyAt[rawIdx]
		textCol := col - stripLead[oldLine]
		if textCol < 0 {
			textCol = 0
		}
		if textCol > len(raw[rawIdx]) {
			textCol = len(raw[rawIdx])
		}
		// applyLead 按裸文的行号排（decorateBlock 里每项对应一个 raw），所以用 rawIdx 取，
		// 不能用 newLine：转成代码块时 newLine 比 rawIdx 大一位，拿它去索引会读到隔壁
		// 那一行，最后一行直接越界。
		return next, start + offsetOf(newLines, newLine) + applyLead[rawIdx] + textCol
	}
	return next, start
}

// stripBlock 去掉那一块的装饰，返回裸文字行、每行对应裸文的第几行（-1 表示整行被删，
// 比如围栏那两行）、以及裸文之前被删掉了几个字节。
func stripBlock(lines []string, kind BlockKind, level int) (raw []string, at []int, lead []int) {
	at = make([]int, len(lines))
	lead = make([]int, len(lines))
	for i := range at {
		at[i] = -1
	}
	add := func(i int, text string, removed int) {
		at[i] = len(raw)
		lead[i] = removed
		raw = append(raw, text)
	}
	switch kind {
	case BlockCode:
		// 围栏可能只有开头那一行（还没写完），结尾就没有。
		for i, line := range lines {
			if fenceMarker(strings.TrimSpace(line)) != 0 {
				at[i], lead[i] = -1, 0
				continue
			}
			add(i, line, 0)
		}
	case BlockHeading:
		for i, line := range lines {
			removed := 0
			if i == 0 {
				removed = headingPrefixLen(line)
			}
			add(i, line[removed:], removed)
		}
	case BlockQuote:
		for i, line := range lines {
			removed := quotePrefixLen(line)
			add(i, line[removed:], removed)
		}
	case BlockList, BlockOrdered, BlockTask:
		for i, line := range lines {
			removed := listItemPrefixLen(line)
			add(i, line[removed:], removed)
		}
	default:
		for i, line := range lines {
			add(i, line, 0)
		}
	}
	return raw, at, lead
}

// decorateBlock 给裸文字行套上目标种类的装饰。返回画好的行、每行落在第几行、以及它
// 前面多了几个字节。代码块多出来的两行围栏让 at 跳一位，这正是「转成代码后光标该落在
// 围栏之后」的答案，不用另外特判。
func decorateBlock(raw []string, kind BlockKind, level int) (out []string, at []int, lead []int) {
	at = make([]int, len(raw))
	lead = make([]int, len(raw))
	for i, text := range raw {
		var line string
		switch kind {
		case BlockHeading:
			// 只在首行加 #：一个段落变成标题是「这一段变成一个标题」，不是「每一行各
			// 变成一个标题」。留在后面的行会自然成为标题下的另一段。
			if i == 0 {
				line = strings.Repeat("#", clampLevel(level)) + " " + text
			} else {
				line = text
			}
		case BlockQuote:
			line = "> " + text
		case BlockList:
			line = "- " + text
		case BlockOrdered:
			line = itoa(i+1) + ". " + text
		case BlockTask:
			line = "- [ ] " + text
		default:
			line = text
		}
		at[i] = len(out)
		lead[i] = len(line) - len(text)
		out = append(out, line)
	}
	if kind == BlockCode {
		// 围栏行挤在最前与最后，中间那几行的 at 整体后移一位。
		for i := range at {
			at[i]++
		}
		out = append([]string{"```"}, append(out, "```")...)
	}
	return out, at, lead
}
