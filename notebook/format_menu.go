package notebook

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// formatGroup 画那一串格式按钮，画进的是父元素那一行——它不再自己包一层 Row：两排合成
// 一排之后，这一串与编辑器命令那一串要在同一个横向滚动容器里，各自包一层就成了并排两个
// 滚动条，谁也不知道该滚哪一个。
//
// 没有正文可改时不画（调用方 noteBody 在没选中任何一篇时画的是空状态，走不到这里；st 为
// 空是库还没绑成那一种现场）：那里没有可改的东西，摆一串按不动的按钮只会让人先去找哪一颗坏了。
func (nw *Window) formatGroup(st *editor.State, disabled bool) {
	a := nw.a
	p := nw.ink()
	if st == nil || st.Buffer == nil {
		return
	}
	nw.insertMenu(st, disabled)
	// 撤销与重做摆在这一排的第二格：刚按过一颗格式按钮的人，第一个要按的就是「撤回」。
	// 走内核那两条命令而不是自己动 buffer——它知道怎么把一笔撤销整块收回来。命令那一串里
	// 原本也有这两颗，如今归在这一处，一排里不出现两次。
	for _, one := range []struct {
		id    string
		icon  string
		label string
		note  string
		cmd   editor.Command
	}{
		{"undo", "undo", "Undo", "Take back what was typed", editor.Undo},
		{"redo", "redo", "Redo", "Put it back", editor.Redo},
	} {
		btn := iconBtn(one.icon, a.tr(one.label), iconCompact)
		btn.Disabled(disabled)
		overlay.RichTooltip(btn, "", a.tr(one.note))
		btn.OnClick(func() {
			if disabled {
				return
			}
			st.Run(one.cmd)
		})
	}
	nw.headingMenu(st, disabled)
	formatGap(p, "format")
	for _, one := range noteInlineFormats() {
		btn := iconBtn(one.icon, a.tr(one.label), iconCompact)
		btn.Disabled(disabled)
		overlay.RichTooltip(btn, "", a.tr(one.note))
		// 已经包着的那一对再按一次就是取消：工具条上那一颗粒按两下该回到原样，
		// 而按下去只是又套一层的是排版软件，不是记事本。
		btn.OnClick(func() {
			if disabled {
				return
			}
			nw.noteWrap(st, one.before, one.after)
		})
	}
	clear := iconBtn("remove-formatting", a.tr("Clear Formatting"), iconCompact)
	clear.Disabled(disabled)
	overlay.RichTooltip(clear, "", a.tr("Take the marks off the chosen words, and leave the words."))
	clear.OnClick(func() {
		if disabled {
			return
		}
		nw.noteClearFormat(st)
	})
	formatGap(p, "blocks")
	for _, one := range noteListFormats() {
		kind := noteListKind(one.id)
		btn := iconBtn(one.icon, a.tr(one.label), iconCompact)
		btn.Disabled(disabled || !notes.CanConvert(kind))
		overlay.RichTooltip(btn, "", a.tr(one.note))
		btn.OnClick(func() {
			if disabled {
				return
			}
			nw.noteTurnBlock(st, kind)
		})
	}
	// 缩进那两颗走内核已有的命令：它知道怎么选中的那些行、怎么一次撤销全回来。
	for _, one := range []struct {
		id    string
		icon  string
		label string
		note  string
		cmd   editor.Command
	}{
		{"indent", "arrow-right-to-line", "Indent", "Push these lines in.", editor.Indent},
		{"outdent", "arrow-left-to-line", "Outdent", "Pull these lines back.", editor.Outdent},
	} {
		btn := iconBtn(one.icon, a.tr(one.label), iconCompact)
		btn.Disabled(disabled)
		overlay.RichTooltip(btn, "", a.tr(one.note))
		btn.OnClick(func() {
			if disabled {
				return
			}
			st.Run(one.cmd)
		})
	}
	formatGap(p, "insert")
	// 右边这几颗是「插一样东西进来」，与插入那一列同一批骨架：常用的五样摆在面上，
	// 剩下的收在那一列里，一排才放得下。
	for _, id := range []string{"link", "image", "table", "code-block", "math-block"} {
		one, ok := a.insertByID(id)
		if !ok {
			continue
		}
		btn := iconBtn(one.icon, a.tr(one.label), iconCompact)
		btn.Disabled(disabled)
		overlay.RichTooltip(btn, "", a.tr(one.note))
		btn.OnClick(func() {
			if disabled {
				return
			}
			nw.noteInsertSkeleton(st, one)
		})
	}
	// 插图那两颗原本单摆在右边，如今只留「插入」那一列里的两条：同一个动作在一排里
	// 出现两次，人就分不清按哪一颗才是他要的那个。
}

// insertMenu 是「插入」那一列：整张骨架表都在那里，工具条上摆不下的都收进来。
// 分组照人心里的那三堆：一块东西、一点行内记号、式子与注记。
//
// 菜单项与「按下去做什么」分成两张表按同一顺序铺开：overlay.MenuItem 只是数据，appMenu
// 拿下标回报，动作必须能在同一张表里按下标找回来，否则第 3 项会做第 4 项的事。
// 插图那两条挂在自己一组的名下：库的菜单没有分隔线，而一个小标题顶得起那道缝。
func (nw *Window) insertMenu(st *editor.State, disabled bool) {
	a := nw.a
	p := nw.ink()
	var list []overlay.MenuItem
	var acts []func()
	for _, group := range []string{"Blocks", "Inline", "Math"} {
		for _, one := range a.insertSkeletons() {
			if one.group != group {
				continue
			}
			list = append(list, overlay.MenuItem{Label: a.tr(one.label), Group: a.tr(group), Disabled: disabled})
			acts = append(acts, func() { nw.noteInsertSkeleton(st, one) })
		}
	}
	list = append(list,
		overlay.MenuItem{Label: a.tr("Picture from a File"), Group: a.tr("Picture"), Disabled: disabled || !a.noteReady},
		overlay.MenuItem{Label: a.tr("Picture from the Clipboard"), Group: a.tr("Picture"), Disabled: disabled || !a.noteReady},
	)
	acts = append(acts, func() { nw.noteInsertFile() }, func() { nw.noteInsertClipboard() })
	a.appMenu("note-insert-menu", formatTrigger(p, "plus", a.tr("Insert"), disabled), a.tr("Insert"), list, -1, func(i int) {
		if i >= 0 && i < len(acts) {
			acts[i]()
		}
	})
}

// headingMenu 是「标题」那一列：正文与六级。它改的是光标所在那一块，与左边那四颗列表
// 同一算法（notes.ConvertBlock），所以这一列与块菜单里的「转为」永远说同一句话。
//
// 名字与对勾说的是「光标所在那一块现在是什么」，而打字与方向键只动编辑器那一格、不推 rev：
// 留在装配那一趟里，刚敲完「## 」那一颗还写着上一块的 Heading 1，要等下一次推 rev 的手势才改口
// ——与本批修掉的大纲不更新是同一条缺口的第四张面孔。挂上同一格 key 重装，只重装这一颗，
// 整排按钮不跟着拆建。kit.Hold 照旧：菜单开着时不拆，等层收了再补一跳，否则点一项就把正开着的
// 弹层拆在自己手里。
func (nw *Window) headingMenu(st *editor.State, disabled bool) {
	ui.DynamicOn(kit.Hold(func() noteTextSeen { return noteTextNow(st) }), func(seen noteTextSeen) {
		nw.headingTrigger(seen, st, disabled)
	})
}

// headingTrigger 是那一颗下拉与它的菜单，从上面那一格 key 的重装里抽出来。
//
// 块名单现算而不取 nw.blocks：重算那一份的 Effect 与这一格 key 是同一声触发，谁先跑不保证——
// 读缓存就会拿到「上一版正文的块」，那颗名字反而慢一版。Buffer.String() 与 notes.Blocks 都不是
// 跟踪读数（见 noteTextNow 那一段），所以这一趟不会给这一格多挂上什么；代价是一次全文分行，
// 与重算那一份同一节奏，只在改一版或挪光标时发生。
//
// 对勾靠下标说：第 0 项是正文，1..6 是六级标题，正好与 noteTurnBlockAt 的 level 同一个数。
// 光标落在列表或引用上时这一列里没有对应行（那两样各有自己的按钮），所以 active 取 -1，
// 一个也不勾。
func (nw *Window) headingTrigger(seen noteTextSeen, st *editor.State, disabled bool) {
	a := nw.a
	p := nw.ink()
	block, has := nw.blockOfLine(seen.line, notes.Blocks(st.Buffer.String()))
	label := a.tr("Plain Text")
	switch {
	case has && block.Kind == notes.BlockHeading:
		label = a.trf("Heading %d", block.HeadingLevel)
	case has:
		label = a.tr(noteKindName(block.Kind))
	}
	list := []overlay.MenuItem{{Label: a.tr("Plain Text"), Disabled: disabled || !has}}
	for level := 1; level <= 6; level++ {
		list = append(list, overlay.MenuItem{Label: a.trf("Heading %d", level), Disabled: disabled || !has})
	}
	active := -1
	switch {
	case disabled || !has:
	case block.Kind == notes.BlockParagraph:
		active = 0
	case block.Kind == notes.BlockHeading && block.HeadingLevel >= 1 && block.HeadingLevel <= 6:
		active = block.HeadingLevel
	}
	nw.a.appMenu("note-heading-menu", formatTrigger(p, "heading-1", label, disabled), label, list, active, func(i int) {
		if i == 0 {
			nw.noteTurnBlock(st, notes.BlockParagraph)
			return
		}
		nw.noteTurnBlockAt(st, notes.BlockHeading, i)
	})
}

// noteWrap 把选中的字包进一对标记，再把已经包着的那一对拿掉。
//
// 取消的那一条要看清两种现场：选区自己带着那一对（**字**），以及光标落在两枚标记中间
// （**字|** 那样按一次就整对去掉）。第二种才是刚插完标记想反悔的人遇到的样子，而它要求
// 改的是选区外头的那两段——不处理的话他会按第二下，得到 **字**。
func (nw *Window) noteWrap(st *editor.State, before, after string) bool {
	if st == nil || st.Buffer == nil || before == "" {
		return false
	}
	buf := st.Buffer
	sel := st.Selection()
	start, end := sel.Start(), sel.End()
	text := buf.Slice(start, end)
	// 单星号的斜体不能把双星号的加粗当自己那一对：先长后短，加粗那颗先认。
	longer := len(before) == 1 && (strings.HasPrefix(text, before+before) ||
		(buf.Slice(max(0, start-1), start) == before && buf.Slice(start, start+1) == before))
	if !longer && len(text) >= len(before)+len(after) &&
		strings.HasPrefix(text, before) && strings.HasSuffix(text, after) {
		inner := text[len(before) : len(text)-len(after)]
		buf.Edit(editor.Edit{Start: start, End: end, Text: inner})
		st.Select(start, start+len(inner))
		nw.afterFormatEdit(st)
		return true
	}
	if !longer && text == "" && start >= len(before) && start+len(after) <= buf.Len() &&
		buf.Slice(start-len(before), start) == before && buf.Slice(end, end+len(after)) == after {
		// 光标在两枚标记之间：整对拆掉，前后各留一个字都不动。
		inner := buf.Slice(start, end)
		buf.Edit(editor.Edit{Start: start - len(before), End: end + len(after), Text: inner})
		st.Select(start-len(before), start-len(before)+len(inner))
		nw.afterFormatEdit(st)
		return true
	}
	wrapped := before + text + after
	buf.Edit(editor.Edit{Start: start, End: end, Text: wrapped})
	if text == "" {
		// 没有选东西就是「光标站在这儿，接下来写的字算这一种」：光标落在两枚标记中间。
		at := start + len(before)
		st.Select(at, at)
	} else {
		st.Select(start, start+len(wrapped))
	}
	nw.afterFormatEdit(st)
	return true
}

// noteClearFormat 把选中的字（没选就是光标那一行）里那些成对的记号拿掉，字留下。
//
// 单星号与下划线不动：那两个与列表项的 "* "、与 host_name 这种写法共用字符，猜错就是把
// 人的正文改坏。链接与图片整条留着——「取消格式」不该顺手删掉别人写的地址。
func (nw *Window) noteClearFormat(st *editor.State) bool {
	if st == nil || st.Buffer == nil {
		return false
	}
	buf := st.Buffer
	sel := st.Selection()
	start, end := sel.Start(), sel.End()
	if start == end {
		line := buf.Pos(start).Line
		start = buf.Offset(editor.Pos{Line: line, Col: 0})
		end = start + len(buf.Line(line))
	}
	old := buf.Slice(start, end)
	cleaned := strings.NewReplacer(
		"**", "", "__", "", "~~", "", "`", "",
		"<u>", "", "</u>", "", "<b>", "", "</b>", "",
		"<i>", "", "</i>", "", "<em>", "", "</em>", "",
		"<mark>", "", "</mark>", "", "<sup>", "", "</sup>", "",
		"<sub>", "", "</sub>", "", "<kbd>", "", "</kbd>", "",
	).Replace(old)
	if cleaned == old {
		return false
	}
	// 链接与图片的方括号留着：那两样是「字 + 地址」，把括号拆了地址就成了正文里的裸字。
	buf.Edit(editor.Edit{Start: start, End: end, Text: cleaned})
	st.Select(start, start+len(cleaned))
	nw.afterFormatEdit(st)
	return true
}

// noteTurnBlock 把光标所在那一块换成一种；已经是这一种就换回正文——那四颗列表按钮与
// 块菜单里的「转为」共用 notes.ConvertBlock，所以来回转换的位移算法只有一份。
func (nw *Window) noteTurnBlock(st *editor.State, kind notes.BlockKind) bool {
	return nw.noteTurnBlockAt(st, kind, 0)
}

// noteTurnBlockAt 是带级数的那一种（标题 1..6）。
func (nw *Window) noteTurnBlockAt(st *editor.State, kind notes.BlockKind, level int) bool {
	block, ok := nw.blockOf(st, nw.blocks)
	if !ok || !notes.CanConvert(kind) {
		return false
	}
	if block.Kind == kind && (kind != notes.BlockHeading || block.HeadingLevel == level) {
		kind, level = notes.BlockParagraph, 0
	}
	if !nw.blockConvert(st, block, kind, level) {
		return false
	}
	nw.afterFormatEdit(st)
	return true
}

// noteInsertSkeleton 把一段骨架插进光标处。块级的那一种在行中间要先换一个行：在「一句
// 话的中途」插出一个围栏，得到的是围栏的第一行带着那半句——那不是任何人想要的结果。
func (nw *Window) noteInsertSkeleton(st *editor.State, one noteInsert) bool {
	if st == nil || st.Buffer == nil || one.insert == "" {
		return false
	}
	buf := st.Buffer
	at := min(max(st.Cursor(), 0), buf.Len())
	lead := ""
	if one.block && !strings.HasPrefix(one.insert, "\n") {
		pos := buf.Pos(at)
		if col := pos.Col; col > 0 && strings.TrimSpace(buf.Line(pos.Line)[:col]) != "" {
			lead = "\n"
		}
	}
	text := lead + one.insert
	buf.Edit(editor.Edit{Start: at, End: at, Text: text})
	caret := len(text)
	if one.caret >= 0 {
		caret = len(lead) + min(one.caret, len(one.insert))
	}
	st.GoTo(buf.Pos(at + caret))
	nw.afterFormatEdit(st)
	return true
}

// afterFormatEdit 是这三步共用的收尾：正文已经变了，就把随正文漂移的那几样（块、标题字号、
// 专注那一块、双链替身）当场重算一遍，而不是等下一帧——下一帧之前那一排按钮的高亮、「标题」
// 那颗的名字都还是上一版的，人刚按下就看到一个旧名字，那比慢一帧更像坏了。
//
// 它们如今本来就会跟着编辑走（followText），这里保留是因为事件那一趟不等帧：菜单还开着，
// 而重算只花一次全文分行的钱。
func (nw *Window) afterFormatEdit(st *editor.State) {
	a := nw.a
	nw.refreshText(st)
	a.noteReindex()
	nw.a.redraw()
}
