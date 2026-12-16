package notes

// 块：正文里被空行分开的那一段连续内容，是「拖动一段」「把这段变成列表」操作的最小
// 单位。liubai 的块手柄干的就是这个层级的事。
//
// 为什么不借 markdown 的 parser.Document 来切：要的是**行区间**，而且必须在人打字的
// 中途保持稳定——半截的围栏、只写了一列的表格、写到一半的列表，parser 会在那
// 些地方把块重新归类，于是块起始行每敲一个字就跳一下，手柄会抖。这里自己切，断开的
// 判据只有「空行」与「ATX 标题行」两条，围栏之内一条也不断，跳不起来。
//
// 标题为什么也算断开：人写完一段直接另起一行敲「# 小标题」，要的是它当场变成标题。
// 大纲这一头本来就逐行认它（headingLevel），块那一头用的是同一个数，不各判各的。
//
// 一个副作用要说清：松散列表（项与项之间有空行）会被切成一项一块，而不是整个列表一块。
// 这对手柄反而更好用——人拖的通常就是那一项。

import (
	"strconv"
	"strings"
	"unicode"
)

// OutlineItem 是大纲里的一行。Line 0 起，直接喂 editor.Pos 跳过去；Slug 与 markdown.View
// 那一份锚点同源，所以阅读态设 md.Anchor 与编辑态 GoTo 用的是同一个数。
type OutlineItem struct {
	Level int
	Text  string
	Line  int
	Slug  string
}

// Outline 列出正文里的标题。跳过围栏之内的 #——代码块里那行 `# comment` 是脚本注释，
// 把它列进大纲会让大纲里出现「comment」这种谁也说不清是哪一节的东西。
func Outline(body string) []OutlineItem {
	lt := splitLines(body)
	var out []OutlineItem
	inFence := byte(0)
	for i := 0; i < lt.count(); i++ {
		line := lt.at(i)
		if marker := fenceMarker(strings.TrimSpace(line)); marker != 0 {
			if inFence == marker {
				inFence = 0
			} else if inFence == 0 {
				inFence = marker
			}
			continue
		}
		if inFence != 0 {
			continue
		}
		head := strings.TrimSpace(line)
		level, ok := headingLevel(head)
		if !ok {
			continue
		}
		text := strings.TrimSpace(strings.TrimLeft(head, "#"))
		out = append(out, OutlineItem{Level: level, Text: text, Line: i, Slug: Slug(text)})
	}
	return out
}

// OutlineBranch 是大纲树上的一行。Depth 是缩进层级（0 起）：Level 从 1 跳到 3 也只在
// 上一层下面挂一级，不然正文里少写一个 # 就会在目录上空出一条谁也不指的缩进。
// Path 是从根到这一节的标识，折叠状态挂在它上面；Branch 说底下还压着更深的一节——
// 没有下属的标题不该有一颗按得动的三角。
type OutlineBranch struct {
	Item   OutlineItem
	Depth  int
	Path   string
	Branch bool
}

// OutlineTree 把摊平的大纲折成树。返回的行序仍是文档顺序（跳行要按 Line 二分），只是
// 每一行带着自己的深度与身份。
//
// Path 用 slug 加同级序号而不是行号：人在某一节里添两行正文，那一节不该因为他刚打过字
// 就自己弹开——行号会跟着挪，同级第几枚不会。同名兄弟（连着两个「待定」）靠那个序号分开。
func OutlineTree(items []OutlineItem) []OutlineBranch {
	out := make([]OutlineBranch, 0, len(items))
	var levels []int   // 从根到当前一节，每一层是几级标题
	var paths []string // 与之对应的 Path
	seen := map[string]int{}
	for _, one := range items {
		for len(levels) > 0 && levels[len(levels)-1] >= one.Level {
			levels, paths = levels[:len(levels)-1], paths[:len(paths)-1]
		}
		parent := ""
		if len(paths) > 0 {
			parent = paths[len(paths)-1]
		}
		at := parent + "\x00" + one.Slug
		n := seen[at]
		seen[at] = n + 1
		path := parent + "/" + one.Slug + "#" + strconv.Itoa(n)
		out = append(out, OutlineBranch{Item: one, Depth: len(levels), Path: path})
		levels = append(levels, one.Level)
		paths = append(paths, path)
	}
	// 文档顺序里下一行更深，这一行就是它的父：补扫一遍得出 Branch，比在上面的栈里顺手记
	// 省事，也不必为最后一个节点特判。
	for i := range out {
		out[i].Branch = i+1 < len(out) && out[i+1].Depth > out[i].Depth
	}
	return out
}

// CollapseOutline 去掉被折叠的那些节的子孙。折叠的那一节自己留下——三角画在它那一行，
// 连自己一起藏掉就没有地方再展开了。
func CollapseOutline(list []OutlineBranch, collapsed map[string]bool) []OutlineBranch {
	if len(collapsed) == 0 {
		return list
	}
	out := make([]OutlineBranch, 0, len(list))
	hiding := -1 // 正在收的是哪一层；遇到同级或更浅的一节就结束
	for _, one := range list {
		if hiding >= 0 {
			if one.Depth <= hiding {
				hiding = -1
			} else {
				continue
			}
		}
		if collapsed[one.Path] {
			hiding = one.Depth
		}
		out = append(out, one)
	}
	return out
}

// Slug 是标题的锚点串，逐字符抄自 mygo/ui/markdown.Slug。为什么抄而不 import：markdown
// 包在 ui 那一侧，而这个包必须能在没有窗口的情况下编译（两分支逐字对账的前提，见
// drift_test.go）。两边规则漂移的后果是阅读态点了标题不滚，而那看起来像 markdown 视图
// 坏了，不会有人怀疑到一个私有函数上。
func Slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// HitLines 列出正文里命中查询的那些行，**0 起**。
//
// 这一条刻意不与 markdown 报上来的 OnTask 行号同口径（那是 1 起）：这里的返回值是拿去
// 喂 editor.Pos.Line 跳行的，多一少一都直接表现成「跳到了上一行」。两处的差异只在
// UI 那一层各减各的加一，包里的行号一律 0 起，只留一个例外才是能记住的规矩。
//
// 词与词之间取并集，与 Matches 共用 Terms：一处用交集一处用并集会让人搜「A|B」时在
// 列表里看到了那一篇、点进去却看不到命中在哪。
func HitLines(query, body string) []int {
	terms := Terms(query)
	if len(terms) == 0 {
		return nil
	}
	lt := splitLines(body)
	var out []int
	for i := 0; i < lt.count(); i++ {
		line := strings.ToLower(lt.at(i))
		for _, term := range terms {
			if strings.Contains(line, term) {
				out = append(out, i)
				break
			}
		}
	}
	return out
}
