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

// lineTable 是正文按行切开的样子，同时记着每行的起始字节。行号与字节区间必须出自同
// 一次切分：分两次数，遇到 CRLF 与多字节字符就会错位，而错位表现为「改了隔壁那一段」。
type lineTable struct {
	text   string
	starts []int
	lines  []string
}

func splitLines(text string) lineTable {
	lt := lineTable{text: text, starts: []int{0}}
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' {
			continue
		}
		line := text[lt.starts[len(lt.starts)-1]:i]
		lt.lines = append(lt.lines, strings.TrimSuffix(line, "\r"))
		lt.starts = append(lt.starts, i+1)
	}
	if last := lt.starts[len(lt.starts)-1]; last <= len(text) {
		lt.lines = append(lt.lines, text[last:])
	}
	return lt
}

func (lt lineTable) count() int { return len(lt.lines) }
func (lt lineTable) at(i int) string {
	if i < 0 || i >= len(lt.lines) {
		return ""
	}
	return lt.lines[i]
}
func (lt lineTable) slice(first, last int) []string {
	if first < 0 {
		first = 0
	}
	if last >= len(lt.lines) {
		last = len(lt.lines) - 1
	}
	if first > last {
		return nil
	}
	return append([]string(nil), lt.lines[first:last+1]...)
}
func (lt lineTable) startOf(i int) int {
	if i < 0 {
		return 0
	}
	if i >= len(lt.starts) {
		return len(lt.text)
	}
	return lt.starts[i]
}

// endOf 是第 i 行末尾的字节位置，不含换行本身。
func (lt lineTable) endOf(i int) int {
	if i < 0 || i >= len(lt.lines) {
		return lt.startOf(i)
	}
	return lt.startOf(i) + len(lt.lines[i])
}

func isBlankLine(line string) bool { return strings.TrimSpace(line) == "" }

// eolOf 看这份正文用的是哪种行尾。只判第一个 CRLF：一份文件里混两种是已经坏了，不再
// 替他决定，按 CRLF 写至少与那一处原本的一致。
func eolOf(text string) string {
	if strings.Contains(text, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

// fenceMarker 认出这一行是不是围栏的一头，返回它是哪种引号（0 不是）。缩进在内不算：
// 我们只处理顶层的围栏，缩进四格以上那是另一种代码块，切不切都不影响手柄。
func fenceMarker(trimmed string) byte {
	if len(trimmed) < 3 {
		return 0
	}
	switch trimmed[0] {
	case '`', '~':
		if strings.HasPrefix(trimmed, strings.Repeat(trimmed[:1], 3)) {
			return trimmed[0]
		}
	}
	return 0
}

// closesFence 只认同种引号收尾：``` 开、~~~ 收在 CommonMark 里不是收尾，认了会让整篇
// 从那里往后都不再出块。尾巴上的空白不影响（编辑器会留）。
func closesFence(line string, marker byte) bool {
	return fenceMarker(strings.TrimSpace(line)) == marker &&
		strings.Trim(strings.TrimSpace(line), string(marker)) == ""
}

// headingLevel 认出 # 到 ###### 加一段文字的标题。
func headingLevel(trimmed string) (int, bool) {
	if trimmed == "" || trimmed[0] != '#' {
		return 0, false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	if n > 6 {
		return 0, false
	}
	rest := trimmed[n:]
	if rest == "" {
		return 0, false // 光秃秃一行 # 是还没写完的标题，不是空标题
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return 0, false // #tag 是标签不是标题
	}
	return n, true
}

// isHeadingLine 认整行（含缩进）是不是一行 ATX 标题。切块与列大纲都走它，两边对
// 「什么算标题」必须给同一个答案，否则大纲列得出、块却把它并进上一段。
func isHeadingLine(line string) bool {
	_, ok := headingLevel(strings.TrimSpace(line))
	return ok
}

func headingPrefixLen(line string) int {
	indent := quoteIndent(line)
	if indent < 0 {
		return 0
	}
	body := line[indent:]
	if _, ok := headingLevel(body); !ok {
		return 0 // #tag 那种不是标题，一个字符都不能删
	}
	i := indent
	for i < len(line) && line[i] == '#' {
		i++
	}
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return i
}

func quotePrefixLen(line string) int {
	i := 0
	for i < len(line) && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '>' {
		return 0
	}
	i++
	if i < len(line) && line[i] == ' ' {
		i++
	}
	return i
}

func splitBullet(line string) (marker, text string, ok bool) {
	if line == "" {
		return "", "", false
	}
	switch line[0] {
	case '-', '*', '+':
	default:
		return "", "", false
	}
	if len(line) < 2 || (line[1] != ' ' && line[1] != '\t') {
		return "", "", false
	}
	return line[:1], strings.TrimSpace(line[2:]), true
}

func splitOrdered(line string) (marker, text string, ok bool) {
	i := 0
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(line) || i > 9 {
		return "", "", false
	}
	if line[i] != '.' && line[i] != ')' {
		return "", "", false
	}
	if i+1 >= len(line) || (line[i+1] != ' ' && line[i+1] != '\t') {
		return "", "", false
	}
	return line[:i+1], strings.TrimSpace(line[i+2:]), true
}

// isTaskItem 认 - [ ] 与 - [x]。勾没勾都算任务项。
func isTaskItem(line string) bool {
	_, _, task, ok := itemContent(line)
	return ok && task
}

// itemContent 拆一个列表项：返回标记之后、文字之前的那几字节长多少（缩进不算，只算
// 本行），以及它带不带任务框。
//
// 为什么返回长度而不直接返回文字：脱装饰时要知道删掉几个字节才能把光标放回去，而把
// "- [ ] " 这一串的长度写死成七的下一位已经错了一次（它是六）。
func itemContent(line string) (text string, consumed int, task, ok bool) {
	rest := line
	if _, _, hit := splitBullet(rest); hit {
		rest, consumed = rest[1:], 1
	} else if marker, _, hit := splitOrdered(rest); hit {
		rest, consumed = rest[len(marker):], len(marker)
	} else {
		return "", 0, false, false
	}
	for len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
		rest, consumed = rest[1:], consumed+1
	}
	if len(rest) >= 4 && rest[0] == '[' && (rest[1] == ' ' || rest[1] == 'x' || rest[1] == 'X') && rest[2] == ']' && (rest[3] == ' ' || rest[3] == '\t') {
		rest, consumed, task = rest[4:], consumed+4, true
	}
	return rest, consumed, task, true
}

func listItemPrefixLen(line string) int {
	indent := quoteIndent(line)
	if indent < 0 {
		return 0
	}
	_, consumed, _, ok := itemContent(line[indent:])
	if !ok {
		return 0
	}
	return indent + consumed
}

// quoteIndent 返回内容开始前的缩进（按空格/制表符），本行是空白时返回 -1。
func quoteIndent(line string) int {
	for i := 0; i < len(line); i++ {
		if line[i] != ' ' && line[i] != '\t' {
			return i
		}
	}
	return -1
}

func isDivider(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	marker := trimmed[0]
	if marker != '-' && marker != '*' && marker != '_' {
		return false
	}
	n := 0
	for i := 0; i < len(trimmed); i++ {
		switch trimmed[i] {
		case marker:
			n++
		case ' ', '\t':
		default:
			return false
		}
	}
	return n >= 3
}

// tableSeparator 认 | --- | :--: | 那一行。
func tableSeparator(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || !strings.Contains(trimmed, "-") {
		return false
	}
	for _, cell := range strings.Split(strings.Trim(trimmed, "|"), "|") {
		// 先去空格再去冒号：先剥冒号的话 " :---: " 两头是空格，剥不动，于是 GitHub 那种
		// | :---: | 居中的表不被当成表——块手柄与 Tab 跳格会一起从这张表上消失。
		cell = strings.Trim(strings.TrimSpace(cell), ":")
		if cell == "" {
			return false
		}
		for i := 0; i < len(cell); i++ {
			if cell[i] != '-' {
				return false
			}
		}
	}
	return true
}

// offsetLine 把块内字节偏移折算成「第几行、行内第几字节」。
func offsetLine(lines []string, rel int) (int, int) {
	used := 0
	for i, line := range lines {
		if rel <= used+len(line) {
			return i, rel - used
		}
		used += len(line) + 1 // 行间的那个 \n
	}
	return len(lines) - 1, 0
}

// offsetOf 是第 n 行在新块里的起始字节偏移。
func offsetOf(lines []string, n int) int {
	if n >= len(lines) {
		n = len(lines) - 1
	}
	if n < 0 {
		return 0
	}
	off := 0
	for i := 0; i < n; i++ {
		off += len(lines[i]) + 1
	}
	return off
}

func clampLevel(level int) int {
	switch {
	case level < 1:
		return 1
	case level > 6:
		return 6
	}
	return level
}

// itoa 省掉一次 strconv 的依赖面：只有列表序号用它，最大也就几千。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
