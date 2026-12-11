package notes

// 双链：正文里写 [[某篇的标题]]，读的时候才知道它指向谁。
//
// 为什么把标题写进正文而不是 ID（这是与 liubai 对齐的一个决定）：正文的唯一真本是
// 用户目录里那个 .md，它要能被别的 Markdown 工具读懂、能被单独拷走、能被手改。一串
// sha 满足不了这三条里的任何一条。代价是改标题要重写引用——那一半由
// RewriteLinksForRename 兜，兜不住（同名歧义）时宁可留下断链也不把引用指向错的那篇。
//
// 目标 ID 只在内存里算（BuildLinks），不进 library.json：索引能从正文现算，存了就会
// 出现「索引说有这条链、正文里没有」这种两边都对不上的状态，而共享库里另一个 app 刚
// 用文本编辑器改过正文，正是这种状态最常出现的现场。

import (
	"encoding/base64"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// stampOf 把笔记上那一串时间读回来。读不动就当最旧：BuildLinks 只用它排同名多篇的先后，
// 一个坏时间戳不该让那一篇永远排不到人点的第一挡。
func stampOf(n Note) time.Time {
	t, err := ParseStamp(n.Updated)
	if err != nil {
		return time.Time{}
	}
	return t
}

// MaxBacklinks 是一篇的「谁引用了我」最多列几条。上限不是为了性能（扫一遍库在几千篇
// 里也就几毫秒），是因为那一块画在正文头上，几百条会把正文挤出屏幕——人要看的是正文，
// 反向链接是索引。超出由 UI 说一句截断。
const MaxBacklinks = 200

// WikiRef 是正文里的一处双链引用。Start/End 是字节区间，含两边的方括号，可直接喂
// editor 的 Selection 与 Replacement。行号一律 0 起（与 editor.Pos.Line 同口径），
// 给人看的「第 N 行」由 UI 加一——包里唯一 1 起的数是 markdown 报上来的 OnTask
// 行号，那一处在 UI 层就减一了，不会流到这里。
type WikiRef struct {
	Title string // ]] 之前、| 之后的那一段，已去首尾空白
	Label string // 显示文字：有 | 时取 | 之后，否则等于 Title
	Line  int    // 引用起始所在行，0 起
	Start int    // 含 [[
	End   int    // 越过 ]]
}

// linkKey 是标题比对的规范形：小写 + 去首尾空白。为什么不是精确匹配：人写 [[网关配置]]
// 与笔记标题「网关配置 」（打字时多带一个空格）该算同一篇，而双链点不动是最难自查的
// 那种坏——它看起来只是「这个链接没生效」，实际上是两条记录差了一个不可见字符。
func linkKey(title string) string {
	return strings.ToLower(strings.TrimSpace(title))
}

// ParseWikiRefs 扫出正文里的双链。它跳过三处不该算引用的地方：围栏代码块（``` 或 ~~~
// 之内）、行内代码（反引号串之内）、链接目标（](...) 之内）。理由不是「那样更严谨」，
// 是这三处都会原样显示给用户：一篇讲 markdown 语法的笔记里写着 [[双链]] 的用法示例，
// 不该因此被记成引用了「双链」那一篇，更不该在改名时被重写。
//
// 一条引用不跨行：[[ 之后要到行尾才能收 ]]，收不到就不算。半截的 [[ 是正在打字的人
// 打的第一个括号，把它当引用会让每次按键都刷一次索引。
func ParseWikiRefs(body string) []WikiRef {
	var refs []WikiRef
	line := 0
	inFence := false
	fence := byte(0)
	for i := 0; i < len(body); {
		c := body[i]
		switch {
		case c == '\n':
			line++
			i++
			continue
		case c == '`' && !inFence:
			// 行首的三反引号是围栏，其余是行内码。行内码跳到配平的那一串为止。
			if run := backtickRun(body[i:]); run >= 3 && atLineStart(body, i) {
				inFence, fence = true, '`'
				i += run
				continue
			}
			i += backtickRun(body[i:])
			for i < len(body) && body[i] != '`' {
				if body[i] == '\n' {
					line++
				}
				i++
			}
			if i < len(body) {
				i += backtickRun(body[i:])
			}
			continue
		case c == '~' && !inFence && atLineStart(body, i) && backtickRun(body[i:]) >= 3:
			inFence, fence = true, '~'
			i += backtickRun(body[i:])
			continue
		case inFence:
			// 围栏里只认行首的同种三引号收尾，别的一律跳过——代码块里出现 [[ 太常见了。
			// 换行由最上面那一挡管（它在 inFence 之前就匹配走了）。
			if c == fence && atLineStart(body, i) && backtickRun(body[i:]) >= 3 {
				inFence, fence = false, 0
				i += backtickRun(body[i:])
				continue
			}
			i++
			continue
		case c == ']' && i+1 < len(body) && body[i+1] == '(':
			// 链接目标：跳到右括号，里面的 [[ 不算引用。
			i += 2
			for i < len(body) && body[i] != ')' {
				if body[i] == '\n' {
					line++
				}
				i++
			}
			if i < len(body) {
				i++
			}
			continue
		case c == '[' && i+1 < len(body) && body[i+1] == '[':
			ref, next, ok := readWikiRef(body, i, line)
			if ok {
				refs = append(refs, ref)
			}
			i = next
			continue
		default:
			i++
		}
	}
	return refs
}

// readWikiRef 从 off 处的 [[ 读一条引用，读到本行第一个 ]] 为止，并报告调用方该从
// 哪里接着扫（next）。
//
// 为什么允许标题里带方括号：笔记真叫「[待办] 网关」，而 [[ 之后找单个 ] 的老规矩会
// 把它判成无效引用——那种失效是静默的，人只会觉得「这个链接怎么不生效」。
// 取第一个 ]] 而不是最后一个，所以多余的括号不会汊进标题：[[a]] b]] 的标题是 a。
//
// 不认的两样：跨行（半截的 [[ 是正在打字的人打的第一个括号），以及嵌了一层 [[
// （[[a[[b]] 那种手误）。后者连中间那段一起吞掉而不只跳过两个字符：否则里面那个
// [[b]] 会被当成一条真引用，凭空给一篇不存在的东西记下一条断链。
func readWikiRef(body string, off, line int) (WikiRef, int, bool) {
	rest := body[off+2:]
	stop := strings.Index(rest, "]]")
	if stop < 0 || strings.ContainsAny(rest[:stop], "\n\r") {
		return WikiRef{}, off + 2, false
	}
	inner := rest[:stop]
	title, label := inner, inner
	if bar := strings.IndexByte(inner, '|'); bar >= 0 {
		title, label = inner[:bar], inner[bar+1:]
	}
	title, label = strings.TrimSpace(title), strings.TrimSpace(label)
	// 吞到 ]] 之后的三种情形：嵌了 [[、标题空、显示文字空。它们都是手误，而不是
	// 「还没写完」——没写完的那一种（找不到 ]] 或跨行）只跳过两个字符。
	if strings.Contains(inner, "[[") || title == "" || label == "" {
		return WikiRef{}, off + 2 + stop + 2, false
	}
	return WikiRef{Title: title, Label: label, Line: line, Start: off, End: off + 2 + stop + 2}, off + 2 + stop + 2, true
}

// backtickRun 数出 s 开头连续的同种引号（` 或 ~）个数。
func backtickRun(s string) int {
	marker := s[0]
	n := 0
	for n < len(s) && s[n] == marker {
		n++
	}
	return n
}

// atLineStart 判断 i 之前（本行内）只有空白。围栏只在行首算围栏，缩进四格以内都算。
func atLineStart(s string, i int) bool {
	for j := i - 1; j >= 0; j-- {
		switch s[j] {
		case ' ', '\t':
			continue
		case '\n':
			return true
		default:
			return false
		}
	}
	return true
}

// LinkIndex 是「小写标题 → 那几篇的 ID」。值用列表而不是单值，是因为共享库里同名两篇
// 是正常状态（两个 app 各建过一篇「调试记录」），把它们压成一个会随机丢一篇。
type LinkIndex map[string][]string

// BuildLinks 从库里现算索引。每次 Load 与每次写正文之后重建一遍——几千篇也就几毫秒，
// 而「缓存一个版本号然后在第三处忘了它」的代价是一整个说不清的错位现场。
func BuildLinks(l Library) LinkIndex {
	idx := make(LinkIndex, len(l.Notes))
	// 同名多篇按更新时间倒序：人点 [[调试记录]] 时更可能想找最近写过的那一篇。
	// 比的是解出来的时刻而不是那串文本——RFC3339Nano 会把纳秒末尾的零抹掉，两串「看
	// 起来一个比一个大」的文本按字节比可能反过来。
	fresh := make(map[string]time.Time, len(l.Notes))
	for _, n := range l.Notes {
		key := linkKey(n.Title)
		idx[key] = append(idx[key], n.ID)
		fresh[n.ID] = stampOf(n)
	}
	for _, ids := range idx {
		slices.SortStableFunc(ids, func(a, b string) int {
			return fresh[b].Compare(fresh[a])
		})
	}
	return idx
}

// Resolve 找标题指向的那一篇。只有唯一命中才算 ok：多篇同名时返回 false 而不是列表
// 第一个——悄悄跳到一个可能错的目标，比承认「这一条我不确定」更难被发现。调用方要拿
// 候选去弹选择，用 Candidates。
func (idx LinkIndex) Resolve(title string) (string, bool) {
	ids := idx[linkKey(title)]
	if len(ids) != 1 {
		return "", false
	}
	return ids[0], true
}

// Candidates 列出标题命中的那几篇 ID（可能 0 个、1 个或多个），按更新时间倒序。
func (idx LinkIndex) Candidates(title string) []string {
	return slices.Clone(idx[linkKey(title)])
}

// Backlink 是「谁引用了我」的一行。Line 0 起，同 WikiRef。
type Backlink struct {
	FromID    string
	FromTitle string
	Snippet   string // 引用所在那一行，按 rune 截到 80
	Line      int
}

// Backlinks 扫全库，列出引用了 id 那一篇的那些篇。
//
// 判定按标题而不是按解析结果：一条 [[调试记录]] 会同时出现在两篇同名笔记的反向链接
// 列表里。这不是疏忽——正向那一次点击确实只能去一篇（Resolve 在歧义时干脆不跳），但
// 「谁写了这句话」与「这句话点去哪」是两件事，按文字找才是对的答案。
func Backlinks(l Library, id string) []Backlink {
	target, ok := l.NoteByID(id)
	if !ok {
		return nil
	}
	key := linkKey(target.Title)
	var out []Backlink
	for _, n := range l.Notes {
		if n.ID == id {
			continue
		}
		for _, ref := range ParseWikiRefs(n.Body) {
			if linkKey(ref.Title) != key {
				continue
			}
			out = append(out, Backlink{
				FromID:    n.ID,
				FromTitle: n.Title,
				Snippet:   snippetLine(n.Body, ref.Line),
				Line:      ref.Line,
			})
			if len(out) >= MaxBacklinks {
				return out
			}
		}
	}
	return out
}

// snippetLine 取出第 line 行并按 rune 截断。按 rune 而不是按字节：一屏里截断半个汉字
// 会画出一个替换字符，而那看起来像是数据坏了。
func snippetLine(body string, line int) string {
	start := 0
	for i := 0; i < line; i++ {
		next := strings.IndexByte(body[start:], '\n')
		if next == -1 {
			return ""
		}
		start += next + 1
	}
	text := body[start:]
	if end := strings.IndexByte(text, '\n'); end >= 0 {
		text = text[:end]
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= 80 {
		return text
	}
	return string([]rune(text)[:80]) + "…"
}

// BrokenLink 是一条指不到任何一篇的引用。人会直接在文件管理器里改 .md、改标题、删掉
// 被链的那一篇——共享目录意味着这三种都会发生，所以断链要能列出来给人看，而不是静默
// 显示成一行加方括号的文字。
type BrokenLink struct {
	FromID    string
	FromTitle string
	Title     string // 引用里写的那个标题
	Line      int
}

// BrokenLinks 列出全库所有解析不到目标的引用（含歧义的那些：多个同名同样算「不知道
// 你要哪一篇」，但 UI 该把歧义与缺失分两句话说——所以这里只报彻底找不到的，歧义交给
// Resolve 返回 false 后由调用方拿 Candidates 分辨）。
func BrokenLinks(l Library, idx LinkIndex) []BrokenLink {
	var out []BrokenLink
	for _, n := range l.Notes {
		for _, ref := range ParseWikiRefs(n.Body) {
			if len(idx[linkKey(ref.Title)]) != 0 {
				continue
			}
			out = append(out, BrokenLink{
				FromID:    n.ID,
				FromTitle: n.Title,
				Title:     ref.Title,
				Line:      ref.Line,
			})
		}
	}
	return out
}

// 渲染时用的两个 scheme。它们只存在于送给 markdown.View 的那一份文本里，永远不落盘。
const (
	// NoteLinkScheme 指向库里那一篇（后面是 ID，十六进制，不需要转义）。
	NoteLinkScheme = "iotgo-note:"
	// MissingLinkScheme 指向一个找不到目标的名字，后面是 base64（RawURL）编码的标题。
	//
	// 为什么不直接把标题放进 URL：标题里有空格会让 markdown 把链接在空格处截断，里有
	// 括号会打断 ] 的配平，里有中文又不确定解析器会不会替我们解码。这一串不给人看（人
	// 看到的是链接文字），所以宁可编码成一个短而确定的串。
	MissingLinkScheme = "iotgo-missing:"
)

// EncodeMissingTitle 把断链的标题编进链接目标。
func EncodeMissingTitle(title string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(title))
}

// DecodeMissingTitle 解回来；解不动（链接不是我们写的那一版）返回 false。
func DecodeMissingTitle(text string) (string, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// RenderLinks 把正文里的双链换成 markdown 链接，只用于喂给 markdown.View。
//
// 落盘的永远是原样：.md 里写的是 [[某篇]]，那是用户的文字。这一份是「怎么看」而不是
// 「怎么存」，所以它可以随索引变化而变——重新打开不必重算，反正每次都从真本现渲染。
//
// 链接文字里的 [ 与 ] 要反斜杠转义（标题里有方括号的笔记真存在，比如「[待办] 网关」），
// 否则渲染出来的那一行 markdown 会自己把自己截断。
func RenderLinks(body string, idx LinkIndex) string {
	refs := ParseWikiRefs(body)
	if len(refs) == 0 {
		return body
	}
	var b strings.Builder
	b.Grow(len(body) + 4*len(refs))
	last := 0
	for _, ref := range refs {
		b.WriteString(body[last:ref.Start])
		b.WriteString("[")
		b.WriteString(escapeLinkText(ref.Label))
		b.WriteString("](")
		if id, ok := idx.Resolve(ref.Title); ok {
			b.WriteString(NoteLinkScheme)
			b.WriteString(id)
		} else {
			b.WriteString(MissingLinkScheme)
			b.WriteString(EncodeMissingTitle(ref.Title))
		}
		b.WriteString(")")
		last = ref.End
	}
	b.WriteString(body[last:])
	return b.String()
}

// escapeLinkText 转义链接文字里的方括号。[ 和 ] 之外不必管：这一串不出现在 URL 位置，
// 星号下划线之类留原样反而让人看到的就是标题本来的样子。
func escapeLinkText(text string) string {
	if !strings.ContainsAny(text, "[]") {
		return text
	}
	var b strings.Builder
	b.Grow(len(text) + 2)
	for i := 0; i < len(text); i++ {
		if c := text[i]; c == '[' || c == ']' {
			b.WriteByte('\\')
		}
		b.WriteByte(text[i])
	}
	return b.String()
}

// RewriteLinksForRename 把全库指向 oldTitle 的引用改成 newTitle，返回改了多少篇。
//
// 只在 oldTitle 唯一命中时动手：两篇同名时改哪一篇都是猜，而猜错的引用会在半年后以
// 「这段笔记怎么指向了个不相干的东西」出现，比一条看得见、点得通的断链难查得多。宁可不改。
//
// 引用写在正文里，正文写在 .md 里，所以这里只改内存的 Body 并交给调用方的一次 Save
// 落盘——绕过闸门直接写文件的话，另一个 app 那一份快照就再也不会采纳这次改动（它的
// 基线还是旧文件的 sha）。
func RewriteLinksForRename(l Library, changedID, oldTitle, newTitle string, now time.Time) (Library, int) {
	key := linkKey(oldTitle)
	if key == "" || linkKey(newTitle) == key {
		return l, 0
	}
	// 除它自己以外还有别的篇顶着旧标题，就不动：改哪一篇都是猜，而猜错的引用会在半年
	// 后以「这段笔记怎么指向了个不相干的东西」出现，比一条看得见、点得通的断链难查得多。
	// 判「除它以外」而不是「总共」，这条规则才不管调用方是先改标题还是后改标题。
	for _, n := range l.Notes {
		if n.ID != changedID && linkKey(n.Title) == key {
			return l, 0
		}
	}
	changed := 0
	for _, n := range l.Notes {
		if n.ID == changedID {
			continue
		}
		body, ok := rewriteRefs(n.Body, key, newTitle)
		if !ok {
			continue
		}
		l = SetBody(l, n.ID, body, now)
		changed++
	}
	return l, changed
}

// rewriteRefs 改写那一篇正文里的引用。正向遍历：新串是从原串的不重叠区间一段段拼出
// 来的，后者不会抰动前者的下标——而「倒着遍历 + 正向切片」会直接给出
// body[last:start] 这种 start 比 last 还小的区间（就是那么 panic 的）。
func rewriteRefs(body, key, newTitle string) (string, bool) {
	refs := ParseWikiRefs(body)
	var hit []WikiRef
	for _, ref := range refs {
		if linkKey(ref.Title) == key {
			hit = append(hit, ref)
		}
	}
	if len(hit) == 0 {
		return body, false
	}
	var b strings.Builder
	b.Grow(len(body))
	last := 0
	for _, ref := range hit {
		b.WriteString(body[last:ref.Start])
		b.WriteString("[[")
		b.WriteString(newTitle)
		if ref.Label != ref.Title {
			// 显示文字是那人自己挑的，标题变了也不该顺手改掉它。
			b.WriteString("|")
			b.WriteString(ref.Label)
		}
		b.WriteString("]]")
		last = ref.End
	}
	b.WriteString(body[last:])
	return b.String(), true
}

// InsertWikiRef 在 at 处插入一条 [[title]] 引用。给斜杠菜单与反向链接面板用：它们要
// 的是同一件事——把「链到某一篇」这件事写到光标那儿。
func InsertWikiRef(body string, at int, title string) string {
	if at < 0 {
		at = 0
	}
	if at > len(body) {
		at = len(body)
	}
	return body[:at] + "[[" + title + "]]" + body[at:]
}
