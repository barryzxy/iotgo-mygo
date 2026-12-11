package notebook

import (
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

// noteTaskMark 找出一行 markdown 里任务框的字节列（从 0 起）与该写成什么。认的是
// GFM 那三种写法：[ ]、[x]、[X]。
//
// 为什么只报列而不是把改好的整行交回去：调用方要用 Buffer.Edit 只换那三个字节。
// 整行换回去、更不要说整篇重建，会把撤销历史和光标一起丢掉——操作员点一下复选
// 框，回头 Ctrl+Z 撤掉的却是他之前写的整段，这是这一处最容易坏的行为。
//
// 已经是那一版了就报 ok=false：勾一下没改变任何东西，不该在撤销链上留一笔，也
// 不该把干净的 buffer 标成改过。
func noteTaskMark(line string, checked bool) (col int, mark string, ok bool) {
	want := "[ ]"
	if checked {
		want = "[x]"
	}
	for i := 0; i+3 <= len(line); i++ {
		if line[i] != '[' {
			continue
		}
		// 中间那位是空格、x 或 X，第三位是右括号，才算一个框。别的不算：
		// 一句 "see [a] here" 里那个 [a] 不是任务，改它会写坏人家写的字。
		if line[i+2] != ']' || (line[i+1] != ' ' && line[i+1] != 'x' && line[i+1] != 'X') {
			continue
		}
		if line[i:i+3] == want {
			return 0, "", false
		}
		return i, want, true
	}
	return 0, "", false
}

// noteCounts 是一篇笔记的行数与字数。行数按内核自己的口径（换行数加一，空文本
// 也算一行），字数按字符不按字节——一句中文占三个字节还是一个字，写的人数的当
// 然后者；换行不计，底栏那句是给写的人估分量用的。
func noteCounts(text string) (lines, chars int) {
	lines = strings.Count(text, "\n") + 1
	for _, r := range text {
		if r == '\n' || r == '\r' {
			continue
		}
		chars++
	}
	return lines, chars
}

// statusText 拼底栏那一句：先说分量，再说存了没。savedAt 是上一次落盘的时
// 刻，从没存过就是零值——那时候说「还没存过」而不是「0 小时前存过」。
//
// 行数字数走 b.count 而不是直接 %d：宿主那一份按中文口径折成「1.2 万」，一篇长笔记
// 数到五位数时这句还读得下去。
func (b *Book) statusText(dirty bool, lines, chars int, savedAt, now time.Time) string {
	part := b.trf("%s lines, %s characters", b.count(lines), b.count(chars))
	switch {
	case dirty:
		// 自动保存离手还有半秒的窗口，这一句就是那半秒里唯一的凭据。
		part += " · " + b.tr("Not saved yet")
	case savedAt.IsZero():
		part += " · " + b.tr("Nothing to save")
	default:
		// 不复用已有的 "Saved %s"：那一句后面接的是「存了几台」，这里接的是
		// Ago 出来的「5 分钟前」，拼在一起就成了「已存下 5 分钟前」。
		part += " · " + b.trf("Last saved %s", b.ago(savedAt, now))
	}
	return part
}

// noteStatus 是正文底下那一句：多少行多少字，加上存了没。算的那一段在 note_edit.go，
// 这里只把它画出来。读的是 app 上那一次落盘的时刻——库是进程一份，「存了没」说的
// 也是那一条键，跟着窗口走就会有两个窗口各说一句。
func (nw *Window) noteStatus() {
	a := nw.a
	p := nw.ink()
	id := nw.view.Selected
	text, dirty := "", false
	if d := a.noteDrafts[id]; d != nil && d.state != nil && d.state.Buffer != nil {
		text = d.state.Buffer.String()
		dirty = a.noteDraftDirty(id)
	}
	lines, chars := noteCounts(text)
	typography.Text(a.statusText(dirty, lines, chars, a.noteSavedAt, time.Now()), typography.TextOptions{Color: p.muted,
		Size: 11}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis(dash))
}

// noteTaskToggle flips a task checkbox in the note being edited. The markdown
// view reports the 1-based line number and the new checked state.
//
// 只换那三个字节，不重排整篇：内核那一笔撤销记的是「一个框」，而旧写法拿新文本整篇
// NewBuffer 重建——看上去一样，实际上操作员点完一个框，Ctrl+Z 撤掉的是他之前写的
// 整段笔记，光标也跳回文首。那是这一处最容易坏、又最难自己发现的行为。
//
// 勾完直接过闸门：一次点击是一个明确的动作，不该等 debounce，也不该在下次切走时
// 才发现没存上。
func (nw *Window) noteTaskToggle(line int, checked bool) {
	a := nw.a
	d := a.noteDraftOf(nw.view.Selected)
	if d == nil || d.state == nil || d.state.Buffer == nil {
		return
	}
	b := d.state.Buffer
	if line < 1 || line > b.LineCount() {
		return
	}
	col, mark, ok := noteTaskMark(b.Line(line-1), checked)
	if !ok {
		// 已经是那一版了：不动 buffer，也就不在撤销链上留一笔空的。
		return
	}
	start := b.Offset(editor.Pos{Line: line - 1, Col: col})
	b.Edit(editor.Edit{Start: start, End: start + 3, Text: mark})
	a.noteFlush(nw.view.Selected)
}
