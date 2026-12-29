package notebook

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// blockHandles 给每一块的起始行挂一枚点，并把行号槽那一次点击接到菜单上。
func (nw *Window) blockHandles(st *editor.State, blocks []notes.Block) {
	p := nw.ink()
	if st == nil {
		return
	}
	marks := make([]editor.GutterMark, 0, len(blocks))
	for _, b := range blocks {
		// 点的颜色用 faint 而不是 hairline：后者在深色主题下与边框同值，一枚看不见的点
		// 比没有点更让人困惑——他会去拖正文，然后发现没有反应。
		marks = append(marks, editor.GutterMark{Line: b.First, Color: p.faint})
	}
	st.GutterMarks = marks
	// 清空 marks 就等于把手柄收回：内核在 LineNumbersOff 时只为「真有 marks」那一趟留出
	// 那一槽的宽度（editor.gutterWidth），所以只预览那一态不必另外处理。
	st.OnGutterClick = func(line int) {
		// 记下哪一行被点，然后 redraw：菜单是画出来的元素，在输入回调那一趟弹不出来。
		nw.blockLine = line
		nw.blockOpenSig().Set(true)
		nw.a.redraw()
	}
}

// blockOpenSig 是那块菜单开没开的那一格。1.0 的 ui.MenuBase 要的是信号而不是指针，
// 而测里那几扇窗口是直接 &Window{a: a} 出来的、没走 newNoteWindow，所以它惰性创建。
func (nw *Window) blockOpenSig() *ui.Signal[bool] {
	if nw.blockOpen == nil {
		nw.blockOpen = ui.NewSignal(false)
	}
	return nw.blockOpen
}

// blockOf 认这一趟菜单要操作哪一块：先是点行号槽记住的那一行，没有就认光标停着的那一行
// （从工具条上那枚按钮打开时，人要的显然是自己正在写的那一块）。落在空行上就没有块。
func (nw *Window) blockOf(st *editor.State, blocks []notes.Block) (notes.Block, bool) {
	line := -1
	if st != nil && st.Buffer != nil {
		line = st.CursorPos().Line
	}
	return nw.blockOfLine(line, blocks)
}

// blockOfLine 是同一件事、行号已经给定那一种：装配那一趟里 CursorPos 是要跟踪的读数，所以
// 挂在编辑器那一格上的重装（工具条上那颗「标题」）把行号从 key 里接过来走这一条，不在重装的
// 那一趟里再读一次 State。
func (nw *Window) blockOfLine(line int, blocks []notes.Block) (notes.Block, bool) {
	if nw.blockLine >= 0 {
		line = nw.blockLine
	}
	return notes.BlockAt(blocks, line)
}

// blockMenu 画手柄那一颗与它的菜单。走 ui.MenuBase 而不是 overlay.AnchorMenu：后者
// 只能由那一次点击打开，而这里还要能被行号槽那一次点击打开——MenuBase 的菜单在 *open
// 为真期间一直显示，谁把它置上都行。
func (nw *Window) blockMenu(st *editor.State, blocks []notes.Block) {
	p := nw.ink()
	a := nw.a
	t := nw.themeFn()
	block, has := nw.blockOf(st, blocks)
	if nw.view.Mode == noteModePreview {
		has = false
	}
	open := nw.blockOpenSig()
	// 不 TrackOpen：行号槽在装配体外 Set(true) 再 redraw，若登记进 Busy，
	// Hold 会冻住这一格，菜单仍按旧 blockLine 装配，上移首块就成空操作。
	// 笔记本推 rev 远没有通信口密，MenuBase 闪一下可接受。
	if !has && open.Peek() {
		// 没有可操作的块就把菜单关掉：从行号槽那一弹到画这一帧之间人可能已经按了
		// Escape，而留一个空菜单只会让他以为这里还有块。写信号约到下一轮：装配体里
		// 写会被报出来，先 Peek 一声也省得每帧都往队列里塞一次空写。
		ui.Current().Post(func() { open.Set(false) })
	}
	m := ui.MenuBase(open)
	// 亮不亮这一态读信号：1.0 里菜单开合不再由「这一帧有没有走到 Popup」决定，
	// 只有把 open 读进背景，那颗手柄才会跟着菜单一起亮、一起灭。
	trigger := m.Trigger.Key("note-block-menu").Style(
		style.Padding(theme.InsetChip.Pad()),
		style.Radius(theme.Inner(t.Radius, 1)),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.Background(func() style.Color {
			if open.Get() {
				return p.hover
			}
			return style.Color{}
		}),
	)
	trigger.Disabled(!has)
	overlay.RichTooltip(trigger, "", a.tr("Move, copy, delete or turn this block into something else."))
	trigger.Children(func() {
		color := p.faint
		if has {
			color = p.muted
		}
		icon.View(icon.Must("grip")).Style(style.Shrink(0), style.TextColor(color), style.Height(13), style.Width(13))
	})
	if !has {
		return
	}
	m.Popup(func(panel ui.Element) { nw.blockItems(m, panel, st, block) })
}

// blockItems 是菜单里那几行。前四项是「整块换一个位置」；最后那项「转为」必须自己改
// 文本——内核没有一种命令叫「把这段变成引用」。
func (nw *Window) blockItems(m *ui.MenuParts, panel ui.Element, st *editor.State, b notes.Block) {
	p := nw.ink()
	a := nw.a
	t := nw.themeFn()
	panel.Style(style.Padding(t.Space(1)), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Border), style.BorderWidth(1))
	// 图标与文字必须包在 Children 里：直接画就挂到了 panel 上，那一行本身是个空壳接不到
	// 点击（实测：点在文字上菜单连关都不关，点在行自己的内边距上才关掉而什么也不做）。
	row := func(el ui.Element, label, iconName string) ui.Element {
		el.Style(style.Gap(8), style.Direction(style.Horizontal), style.Align(style.Center), style.Padding(theme.InsetBar.Pad()), style.Radius(theme.Inner(t.Radius, 2)))
		el.Children(func() {
			icon.View(icon.Must(iconName)).Style(style.Shrink(0), style.TextColor(p.muted), style.Height(12), style.Width(12))
			typography.Text(a.tr(label), typography.TextOptions{Size: t.FontSize}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		})
		return el
	}
	// 点击时再认块、再算区间：行号槽改 blockLine 后若 Hold 冻住了装配，闭包里的 b
	// 仍是旧块（首块上移空操作）。blockOf 读的是此刻的 blockLine。
	//
	// 不再「谁改了正文就少画后面的」：1.0 里菜单一次装配完所有行，真按下去时菜单本就随之
	// 收掉，那道顺序判断只会凭空抽掉后面的行。
	body := st.Buffer.String()
	row(m.Item(), "Move Block Up", "move-up").OnClick(func() {
		cur, ok := nw.blockOf(st, nw.blocks)
		if !ok {
			return
		}
		edit, _ := notes.MoveBlock(nw.blocks, st.Buffer.String(), cur, true)
		nw.blockApply(st, edit)
	})
	row(m.Item(), "Move Block Down", "move-down").OnClick(func() {
		cur, ok := nw.blockOf(st, nw.blocks)
		if !ok {
			return
		}
		edit, _ := notes.MoveBlock(nw.blocks, st.Buffer.String(), cur, false)
		nw.blockApply(st, edit)
	})
	row(m.Item(), "Duplicate Block", "copy").OnClick(func() {
		cur, ok := nw.blockOf(st, nw.blocks)
		if !ok {
			return
		}
		edit, _ := notes.DuplicateBlock(nw.blocks, st.Buffer.String(), cur)
		nw.blockApply(st, edit)
	})
	del := row(m.Item(), "Delete Block", "trash")
	del.Style(style.Background(style.Palette.Danger.Alpha(0.10)), style.TextColor(style.Palette.Danger))
	del.OnClick(func() {
		cur, ok := nw.blockOf(st, nw.blocks)
		if !ok {
			return
		}
		edit, _ := notes.DeleteBlock(nw.blocks, st.Buffer.String(), cur)
		nw.blockApply(st, edit)
	})
	// 两条分隔线各带自己的 key：Divider 在内侧以同一个名字画线，同屏两次不给 key 就撞在
	// 同一个身份上。
	layout.Divider(layout.DividerOptions{}).Key("block-sep-act").Style(style.Margin(4, 0))
	// 表格那一组只在这一块确实是表格时才插进来：在一不是表的段落里出现「删掉这一列」只是
	// 噪声，而增删行列动的是列，块菜单那四项动的是整块，两件事不该搅在一排里。
	if b.Kind == notes.BlockTable {
		nw.tableItems(m, st, body, b, row)
		layout.Divider(layout.DividerOptions{}).Key("block-sep-table").Style(style.Margin(4, 0))
	}
	// Submenu 自己带回那颗做触发器的菜单项，所以只要把它交给 row 打扮一下；
	// 「转为」那一列是它的子菜单，不再往父菜单的 parts 上接。
	turn := m.Submenu()
	row(turn.Trigger, "Turn Into", "wand-sparkles")
	turn.Popup(func(sub ui.Element) {
		sub.Style(style.Padding(4), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Border), style.BorderWidth(1))
		nw.blockTurnInto(turn, st, b)
	})
}

// blockTurnInto 是「转为」那一列。只列 notes.CanConvert 收下的种类：表格与分隔线插不进
// 一段散文（要么把整段塞进一个格子，要么把文字丢掉），那两样在斜杠菜单里以骨架出现。
func (nw *Window) blockTurnInto(m *ui.MenuParts, st *editor.State, b notes.Block) {
	p := nw.ink()
	a := nw.a
	t := nw.themeFn()
	pick := func(kind notes.BlockKind, level int, label, iconName string) {
		el := m.Item()
		el.Style(style.Gap(8), style.Direction(style.Horizontal), style.Align(style.Center), style.Padding(theme.InsetBar.Pad()), style.Radius(theme.Inner(t.Radius, 2)))
		el.Children(func() {
			icon.View(icon.Must(iconName)).Style(style.Shrink(0), style.TextColor(p.muted), style.Height(12), style.Width(12))
			typography.Text(label, typography.TextOptions{Size: t.FontSize}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		})
		if b.Kind == kind && (kind != notes.BlockHeading || b.HeadingLevel == level) {
			el.Style(style.Background(style.Palette.Accent.Alpha(0.14)))
		}
		el.OnClick(func() { nw.blockConvert(st, b, kind, level) })
	}
	for level := 1; level <= 6; level++ {
		pick(notes.BlockHeading, level, a.trf("Heading %d", level), "heading-1")
	}
	layout.Divider(layout.DividerOptions{}).Key("turn-sep").Style(style.Margin(4, 0))
	kinds := []struct {
		kind  notes.BlockKind
		label string
		icon  string
	}{
		{notes.BlockParagraph, "Plain Text", "type"},
		{notes.BlockList, "Bulleted List", "list"},
		{notes.BlockOrdered, "Numbered List", "list-ordered"},
		{notes.BlockTask, "Task List", "list-checks"},
		{notes.BlockQuote, "Quote", "quote"},
		{notes.BlockCode, "Code Block", "code"},
	}
	for _, one := range kinds {
		if !notes.CanConvert(one.kind) {
			continue
		}
		pick(one.kind, 0, a.tr(one.label), one.icon)
	}
}

// blockApply 把 notes 算好的那一截换进 buffer。它必须是一次 Edit：一次 Edit 在撤销链
// 上就是一笔，人按了一次就该 Ctrl+Z 一次回到他按之前。
func (nw *Window) blockApply(st *editor.State, e notes.BlockEdit) bool {
	if st == nil || st.Buffer == nil || e.End < e.Start {
		return false
	}
	if e.Start == e.End && e.Text == "" {
		return false // 没算出可动的区间（已经在最上一块）：不留一笔空的撤销。
	}
	buf := st.Buffer
	buf.Edit(editor.Edit{Start: e.Start, End: e.End, Text: e.Text})
	if pos := min(max(e.Caret, 0), buf.Len()); pos >= 0 {
		st.GoTo(buf.Pos(pos))
	}
	nw.blockLine = -1
	nw.afterFormatEdit(st)
	return true
}

// blockConvert 把这一块换成另一种，返回它是否真的动了。
//
// 换的是「这一块自己」而不是整篇：先用 BlockSpan 圈出它的字节区间，把那一截单独喂给
// ConvertBlock，再一次 Edit 换回去。这样撤销链上只有一笔（Ctrl+Z 撤掉的是这次格式变更，
// 不是他之前打的整段），而整篇替换会把光标与滚动位置一起甩走。
func (nw *Window) blockConvert(st *editor.State, b notes.Block, kind notes.BlockKind, level int) bool {
	if st == nil || st.Buffer == nil {
		return false
	}
	buf := st.Buffer
	start, end := notes.BlockSpan(buf.String(), b)
	if end <= start {
		return false
	}
	rel := notes.Block{Kind: b.Kind, First: 0, Last: b.Last - b.First, HeadingLevel: b.HeadingLevel}
	caret := st.Cursor() - start
	if caret < 0 {
		caret = 0
	}
	out, moved := notes.ConvertBlock(buf.Slice(start, end), rel, kind, level, caret)
	if out == buf.Slice(start, end) {
		// 没变成一样东西（同种之间互转，或那种转不了）：不留一笔空的撤销。
		return false
	}
	buf.Edit(editor.Edit{Start: start, End: end, Text: out})
	if pos := start + moved; pos >= 0 && pos <= buf.Len() {
		st.GoTo(buf.Pos(pos))
	}
	nw.blockLine = -1
	nw.a.redraw()
	return true
}
