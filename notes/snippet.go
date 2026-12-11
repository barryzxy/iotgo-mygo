package notes

import (
	"strings"
)

// 从终端把选中的那一段屏幕文字存成一篇笔记时要算的东西都在这一档：标题取哪一句、
// 正文怎么把「这段是从哪儿抄来的」与选中的那段摆在一起、围栏要几格长。
//
// 为什么不在 internal/app 里就地拼：这几条全是「给一段带换行与反引号的文本，怎么写进
// markdown 才不会被它自己截断」，只有纯函数才能测到底；而它在窗口那一层每多一行，
// 下一个人就得先在头脑里跑一遍帧循环才知道它什么时候被调用。
//
// 算式不认界面语言，也不认 ssh 与 telnet 这些说法：要显示的词都由调用方写成串递进来
// （同 Migration 把 T("Notebook (migrated)") 递进来是一个路子），这一头只负责把它们
// 排成一段正文。

// MaxSnippetTitle 是标题与元信息那一行的长度上限，按字符算而不是按字节。屏幕上的
// 第一行常常是一整条命令带着十个参数，留全了树里那一行就看不见别的字了；按字节切会
// 把中文标题末尾那个字切成半个。
const MaxSnippetTitle = 80

// snippetEllipsis 是截断留下的那一个记号。它不是字，不需要跟着界面语言走：中文与
// 英文里它都是「后面还有」那一个省略号。
const snippetEllipsis = "…"

// SnippetLabels 是元信息那几行的名，由调用方按界面语言写好。为什么单列一个结构体
// 而不是把整句写进算式：这一包不认识语言，而这些行是人在笔记里要读到的字。
type SnippetLabels struct {
	Time    string
	Place   string
	Profile string
	Note    string
}

// SnippetMeta 是这段屏幕文字的来历。值允许为空——本机 Shell 没有地址，没选配置档的
// 会话没有名字——空着的那一行不会进正文，因为一行「抄自：」后面什么都没有，比不写
// 这一行更让人以为是软件出了错。
type SnippetMeta struct {
	Labels  SnippetLabels
	Time    string
	Place   string
	Profile string
	Note    string
}

// SnippetWant 是三档勾选：哪几样跟着正文一起写进去。
type SnippetWant struct {
	Time    bool
	Place   bool
	Profile bool
}

// SnippetTitle 是这篇该叫什么：选中那一段里第一句有字的行，去掉首尾空白，太长就截断
// 并留一个省略号。全空（只有空白与换行）返回空串，让调用方按「没有标题」处理——
// noteFlush 那边有它自己的占位串，这里再猜一个就成两个各说各的。
//
// 取第一行而不是第一句命令：从屏幕上选一段，选中的多半是一条命令带着它的输出，而
// 树里那一行要的是一眼认得出这是哪一次的线索，第一行就是那一条命令。
func SnippetTitle(text string) string {
	for _, line := range snippetLines(text) {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		return snippetClip(s)
	}
	return ""
}

// SnippetBody 是把一段屏幕文字写成正文：先元信息那几行，再一个围栏把选中的那段包住。
//
// 元信息用列表而不是表格或 > 引用，而且一行一句：这三行是这篇的来历，不是抄来的
// 内容，跟选中的那段混在同一个围栏里就分不清哪几行是人选的、哪几行是软件加的。
//
// 选中的那段一定进围栏而不是裸着写：屏幕上的一行 "1. 先看这个" 裸着写会被 markdown
// 重排成一个有序列表，一行 "# x" 会变成这篇的又一个标题，而人抄它就是为了抄那几行字
// 本身的样子。
//
// 围栏比选中内容里最长的一串反引号多一格（至少三格）：抄的常常是 shell 里的一条命令
// 或一段 markdown，里面就带着 ```。三格的围栏遇上一串三个以上的反引号会当场把正文
// 截成两截，后半截被当成普通文字重排。
func SnippetBody(text string, meta SnippetMeta, want SnippetWant) string {
	body := strings.TrimRight(strings.Join(snippetLines(text), "\n"), "\n")
	var out []string
	out = snippetRow(out, meta.Labels.Time, meta.Time, want.Time)
	out = snippetRow(out, meta.Labels.Place, meta.Place, want.Place)
	if want.Profile {
		// 配置档名与它的备注归同一个勾选：两样说的都是「在哪台机器上、这台机器
		// 被人记了什么」，分成两档就是让人为一个信息点两次。
		out = snippetRow(out, meta.Labels.Profile, meta.Profile, true)
		out = snippetRow(out, meta.Labels.Note, meta.Note, true)
	}
	if strings.TrimSpace(body) == "" {
		// 剩下只有空白与换行时不写围栏：一个空围栏在预览里是一个空代码块，看着像
		// 「抄到了东西但看不见」。人在框里把字删干净了就是什么都不要了。
		// 判空只看空白字：终端复制出来的一行常常带着排版的尾部空格。
		return strings.Join(out, "\n")
	}
	fence := snippetFence(body)
	block := fence + "\n" + body + "\n" + fence
	if len(out) == 0 {
		return block + "\n"
	}
	// 元信息一行一句连着写，与围栏之间空一行：markdown 里紧挨着围栏的那一行会被
	// 当成同一段的续行，而贴着上一段的 ``` 不成栏——开栏的那一行必须自己独占一行。
	return strings.Join(out, "\n") + "\n\n" + block + "\n"
}

// snippetRow 往元信息那一档加一行：勾上了、名与值都不空才加。值只留一行——备注可以
// 是人写的三句话，而这一档一行一句，塞进整段就多出一段没有围栏包着的文字，读的人
// 分不清哪句是备注、哪句是抄来的。
func snippetRow(out []string, label, value string, on bool) []string {
	if !on {
		return out
	}
	label = strings.TrimSpace(label)
	one := snippetClip(snippetOneLine(value))
	if label == "" || one == "" {
		return out
	}
	return append(out, "- **"+label+"** "+one)
}

// snippetLines 把内核给的那一段按终端的换行拆开：\r\n、\n 与单独的 \r 都算断一行。
// 先压 \r\n 再管剩下的 \r，否则 Windows 上的一处换行会被拆成两行。为什么要在意：
// 选一段跨两行的东西，复制出来带的是 \r\n，原样进围栏就在每行末尾留下一个看不见的
// \r，markdown 把它读成硬换行，而导出成 .md 以后 diff 出来的也是这一些。
func snippetLines(text string) []string {
	s := strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(strings.ReplaceAll(s, "\r", "\n"), "\n")
}

// snippetOneLine 把一行里头的换行换成空格：宁可让「配置档备注」那一句连着显示，也
// 不让它把元信息那一档撑成两档。
func snippetOneLine(value string) string {
	return strings.Join(snippetLines(value), " ")
}

// snippetClip 去掉首尾空白并按字符截断，截过就补一个省略号。省略号补在 trim 之后：
// 砍下来的尾巴正好是个空格时，"x " 与 "x" 在标题里是同一句，而带着尾巴的那一句在
// 树里看着像还没写完。
func snippetClip(s string) string {
	s = strings.TrimSpace(s)
	if runes := []rune(s); len(runes) > MaxSnippetTitle {
		return strings.TrimSpace(string(runes[:MaxSnippetTitle])) + snippetEllipsis
	}
	return s
}

// snippetFence 是包住这一段要的反引号个数：三个起，选中内容里最长的一串反引号够到
// 三个以上就比它多一个。CommonMark 的规矩是闭栏的格子数必须不少于开栏的，所以
// "````" 开栏才闭得住里面那个 "```"。
func snippetFence(text string) string {
	longest, run := 0, 0
	for _, r := range text {
		if r != '`' {
			run = 0
			continue
		}
		run++
		if run > longest {
			longest = run
		}
	}
	n := 3
	if longest >= n {
		n = longest + 1
	}
	return strings.Repeat("`", n)
}
