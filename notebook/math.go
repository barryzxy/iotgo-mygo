package notebook

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// noteMath 是一行 $$...$$ 的画法。本包没带 TeX 排版器（那是 KaTeX 那一档东西），所以画
// 的是原文加一层底，并且在提示里说清「这是没排版的公式原文」——装成排版比承认没排版更
// 坏：人会开始怀疑自己看到的每一个符号。
func (nw *Window) noteMath(tex string) {
	p := nw.ink()
	a := nw.a

	box := ui.Column().Style(style.BorderColor(p.hairline), style.BorderWidth(1), style.Background(p.sidebar), style.Radius(4), style.Padding(theme.InsetRow.Pad()), style.Align(style.Center), style.Gap(2))
	overlay.RichTooltip(box, "", a.tr("This is the TeX of a formula, not typeset maths."))
	box.Children(func() {
		// 等宽走库的 MonoFont()：没配自定义等宽栈时它就是 "monospace"，配了则整块与行内
		// 一起跟着走——硬写族名会让这两处在一个配了等宽字体的机器上长成两种字。
		typography.Text(tex, typography.TextOptions{Mono: true, Size: 13, Color: style.Palette.Text}).Style(style.MaxWidth(520))
		typography.Text(a.tr("Formula (TeX, not typeset)"), typography.TextOptions{Size: 10, Color: style.Palette.TextMuted})
	})
}

// noteInlineMath 是文中 $...$ 的画法：等宽、一层底，跟着字走。行内不放那一句说明——
// 一张 tooltip 为一个符号弹一次是骚扰，说明写在整块公式那一张卡上。
func (nw *Window) noteInlineMath(tex string, size float32) (markdown.InlineObject, bool) {
	ink := nw.ink()
	if tex == "" || size <= 0 {
		return markdown.InlineObject{}, false
	}

	pad := size * 0.22
	mono := theme.MonoFont()
	l := ui.ShapeText(tex, style.Of(style.Font(mono), style.FontSize(size)), 0)
	w, h := l.Width, l.Height
	if w <= 0 || h <= 0 {
		return markdown.InlineObject{}, false
	}
	// Height 是基线以上、Depth 是基线以下：让量出来的那一截按行内文字的惯例分两段，
	// 公式就不会整块浮在句子上面（那看起来像是坏了）。
	depth := size * 0.22
	return markdown.InlineObject{
		Width:  w + pad*2,
		Height: max(h-depth, size*0.4),
		Depth:  depth,
		Draw: func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, ink.sidebar, 3)
			p.RichText(r.X+pad, r.Y, 0, ui.Span{
				Text: tex, Style: style.Of(style.Font(mono), style.FontSize(size), style.TextColor(ink.text)),
			})
		},
	}, true
}

// noteHitLine 是搜索态那一行该说的行号（1 起，给人看的数）。没有搜索串、是个文件夹或
// 那一篇没命中都返回 false。它扫的是草稿而不是库里的正文：树里那一句匹配（notes.Matches）
// 用的也是草稿，两处看的必须是同一份字，否则「命中第 12 行」会指到没写上去的地方。
func (nw *Window) noteHitLine(row notes.Row) (int, bool) {
	query := strings.TrimSpace(nw.view.Query)
	if query == "" || row.Folder {
		return 0, false
	}
	body := ""
	if d := nw.a.noteDrafts[row.ID]; d != nil && d.state != nil && d.state.Buffer != nil {
		body = d.state.Buffer.String()
	} else if n, ok := nw.a.noteLib.NoteByID(row.ID); ok {
		body = n.Body
	}
	hits := notes.HitLines(query, body)
	if len(hits) == 0 {
		return 0, false
	}
	return hits[0] + 1, true
}

// noteJumpLine 从树里那一枚行号跳到正文的第几行（0 起）。换篇要过闸门（noteGoToNote 自己
// 过），而只预览那一态没有编辑器可跳，所以先切到编辑态——人按「第 12 行」要的正是看见
// 那一行写着什么，不是再看一次排版结果。
func (nw *Window) noteJumpLine(id string, line int) {
	a := nw.a
	if id != nw.view.Selected && !nw.noteGoToNote(id) {
		return
	}
	if nw.view.Mode == noteModePreview {
		if !a.noteFlush(nw.view.Selected) {
			return
		}
		nw.view.Mode = noteModeEdit
	}
	nw.jumpLine = max(0, line)
	nw.viewChanged()
	a.redraw()
}
