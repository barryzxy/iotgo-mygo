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

// BlockKind 是一块是什么。BlockTable 与 BlockDivider 只读不写：见 CanConvert。
type BlockKind uint8

const (
	BlockParagraph BlockKind = iota
	BlockHeading
	BlockList
	BlockOrdered
	BlockTask
	BlockQuote
	BlockCode
	BlockTable
	BlockDivider
)

// Block 是一块的位置。行号 0 起、含两端，与 editor.Pos.Line 同口径。
type Block struct {
	Kind         BlockKind
	First, Last  int
	HeadingLevel int // 仅 BlockHeading 有意义，1..6
}

// Blocks 把正文切成顶层块。围栏没闭合时那一路跑到正文末尾——半截的 ``` 是正在写代码
// 的人打的头三个字符，把它当普通段落会让整段代码里的每一行都成为一个块。
func Blocks(body string) []Block {
	lt := splitLines(body)
	var out []Block
	for i := 0; i < lt.count(); {
		if isBlankLine(lt.at(i)) {
			i++
			continue
		}
		first := i
		if marker := fenceMarker(lt.at(i)); marker != 0 {
			i++
			for i < lt.count() && !closesFence(lt.at(i), marker) {
				i++
			}
			if i < lt.count() {
				i++ // 收尾那一行也算块内
			}
			out = append(out, Block{Kind: BlockCode, First: first, Last: i - 1})
			continue
		}
		for i < lt.count() && !isBlankLine(lt.at(i)) {
			i++
		}
		out = append(out, classifyBlock(lt, first, i-1))
	}
	return out
}

// BlockAt 找包含第 line 行的那一块。找不到（空行上）返回 false：手柄该不出，而不是
// 把上一次选中的那块留着——那是「点了个空处却把隔壁那段搬走了」的成因。
func BlockAt(blocks []Block, line int) (Block, bool) {
	// 二分：块按行号升序排好，而一屏里几十块线性扫过去虽然也不慢，但光标每帧都问一次。
	i, j := 0, len(blocks)-1
	for i <= j {
		mid := (i + j) / 2
		switch b := blocks[mid]; {
		case line < b.First:
			j = mid - 1
		case line > b.Last:
			i = mid + 1
		default:
			return b, true
		}
	}
	return Block{}, false
}

// BlockSpan 返回那一块的字节区间，end 不含行尾换行。给 editor 的 Select：块菜单里
// 「复制这块」与「删掉这块」就是把这一区间圈出来再动它。
//
// 不含结尾换行是有意的：含了的话「上移最后一块」会把块后那个空行一起搬走，块的边界
// 挪了一位，下一次再点手柄时它已经不是那块了。
func BlockSpan(body string, b Block) (start, end int) {
	lt := splitLines(body)
	return lt.startOf(b.First), lt.endOf(b.Last)
}

// BlockEdit 是对一整块做一次替换要动的字节区间、换上的新文本，以及换完之后光标该落在
// 哪。Start/End 与 editor.Edit 同口径（End 不含），Caret 是绝对字节偏移。
type BlockEdit struct {
	Start, End int
	Text       string
	Caret      int
}

// blockIndex 认这一块在那一列里的第几个。不比指针而比行号：Blocks 每帧重切，同一块每次
// 都是一个新的结构体值。
func blockIndex(blocks []Block, b Block) int {
	for i, one := range blocks {
		if one.First == b.First && one.Last == b.Last {
			return i
		}
	}
	return -1
}

// MoveBlock 把第 b 那一块与紧挨着它的上（下）一块调换位置，没有那一块时返回 false。
//
// 为什么不用 editor 的 MoveLinesUp：那条命令搬的是「选中的那些行」，一次一行，而块与块
// 之间隔着一个空行——第一下只把这块与那个空行对调（看上去像没反应），第二下才真的越过
// 隔壁那块。人按的是「上移这块」，要的是一次就换过去。整块算好再一次替换，撤销链上仍然
// 只有一笔（一次 Edit 就是一笔，与 ConvertBlock 同一个讲究）。
//
// 两块之间固定留一个空行：原来隔两行、换完还留两行当然更好，但 Blocks 只把「非空的连续
// 行」算作一块，中间究竟几个空行不在块的信息里，硬猜会把人本来排好的间距挪歪。
func MoveBlock(blocks []Block, body string, b Block, up bool) (BlockEdit, bool) {
	i := blockIndex(blocks, b)
	j := i - 1
	if !up {
		j = i + 1
	}
	if i < 0 || j < 0 || j >= len(blocks) {
		return BlockEdit{}, false
	}
	top, bottom := blocks[i], blocks[j]
	if up {
		top, bottom = blocks[j], blocks[i]
	}
	lt := splitLines(body)
	eol := eolOf(body)
	upper := strings.Join(lt.slice(top.First, top.Last), eol)
	lower := strings.Join(lt.slice(bottom.First, bottom.Last), eol)
	at := lt.startOf(top.First)
	end := lt.endOf(bottom.Last)
	// 上移时这一块到了区间开头，下移时它落在隔壁那块与那个空行之后。
	caret := at
	if !up {
		caret = at + len(lower) + 2*len(eol)
	}
	return BlockEdit{Start: at, End: end, Text: lower + eol + eol + upper, Caret: caret}, true
}

// DuplicateBlock 在这一块下面再放一块同样的，光标落在新的那一块上。
func DuplicateBlock(blocks []Block, body string, b Block) (BlockEdit, bool) {
	if blockIndex(blocks, b) < 0 {
		return BlockEdit{}, false
	}
	lt := splitLines(body)
	eol := eolOf(body)
	at := lt.endOf(b.Last)
	text := eol + eol + strings.Join(lt.slice(b.First, b.Last), eol)
	return BlockEdit{Start: at, End: at, Text: text, Caret: at + 2*len(eol)}, true
}

// DeleteBlock 去掉这一块，连带它那一个空行分隔：只删文字会把两个空行留在那里，删几次
// 之后正文就成了一片空白行。接缝上空行在删的那一块下面就拿下面的（下面没内容了才拿
// 上面的），所以无论从中间还是从末尾删，结果都是「少了一块，间距不变」。
func DeleteBlock(blocks []Block, body string, b Block) (BlockEdit, bool) {
	if blockIndex(blocks, b) < 0 {
		return BlockEdit{}, false
	}
	lt := splitLines(body)
	eol := eolOf(body)
	start, stop := lt.startOf(b.First), lt.startOf(b.Last+1)
	if stop < start {
		stop = start
	}
	tail := body[stop:]
	switch {
	case strings.HasPrefix(tail, eol):
		// 接缝上那个空行原本是这一块的上下分隔，块走了它也该走。
		stop += len(eol)
	default:
		for strings.HasSuffix(body[:start], eol+eol) {
			start -= len(eol)
			if start <= 0 {
				break
			}
		}
	}
	return BlockEdit{Start: start, End: stop, Text: "", Caret: start}, true
}

// classifyBlock 认那一组的种类。只看首行的标记，因为「这一段是不是列表」在人眼里就是
// 看它开头写了什么；把中间某行也拿去判会让一段引用里的一行带 - 被当成列表起点。
func classifyBlock(lt lineTable, first, last int) Block {
	b := Block{Kind: BlockParagraph, First: first, Last: last}
	head := strings.TrimSpace(lt.at(first))
	if level, ok := headingLevel(head); ok {
		b.Kind, b.HeadingLevel = BlockHeading, level
		return b
	}
	if isDivider(head) {
		b.Kind = BlockDivider
		return b
	}
	if strings.HasPrefix(head, ">") {
		b.Kind = BlockQuote
		return b
	}
	if tableSeparator(lt.at(first+1)) && strings.Contains(head, "|") {
		b.Kind = BlockTable
		return b
	}
	// 列表要看完整一段：第一项是 - 而第二项是 1. 的（人手写的混排），认无序那一个开头。
	anyTask := false
	anyBullet := false
	anyOrdered := false
	for i := first; i <= last; i++ {
		line := strings.TrimSpace(lt.at(i))
		if _, _, ok := splitBullet(line); ok {
			anyBullet = true
			if isTaskItem(line) {
				anyTask = true
			}
		} else if _, _, ok := splitOrdered(line); ok {
			anyOrdered = true
		}
	}
	switch {
	case anyTask:
		b.Kind = BlockTask
	case anyBullet:
		b.Kind = BlockList
	case anyOrdered:
		b.Kind = BlockOrdered
	}
	return b
}
