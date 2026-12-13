package notebook

import (
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// noteAnchor 把「预览该滚到哪一锚」写进信号。惰性建：测试里那几扇窗口是直接
// &Window{a: a} 出来的，没走 newNoteWindow，构造函数里的初始化轮不到它们。
func (nw *Window) noteAnchor(url string) {
	if nw.mdAnchor == nil {
		nw.mdAnchor = ui.NewSignal(url)
		return
	}
	nw.mdAnchor.Set(url)
}

// noteAnchorValue 是 markdown.Options.Anchor 要的取值函数：没锚可去时报空串，
// View 就不滚。同样要 nil 安全，原因同上。
func (nw *Window) noteAnchorValue() string {
	if nw.mdAnchor == nil {
		return ""
	}
	return nw.mdAnchor.Get()
}

// noteSplitMin 是两半各自的下限（DIP），与 layout.SplitPane 拖动钳位同一数。
const noteSplitMin = float32(40)

// noteSplitWidth 把 0~100 的份额换成编辑那一半的宽度（DIP）。
func noteSplitWidth(percent, room, grip float32) float32 {
	x := room - grip
	if x <= 0 {
		return 0
	}
	lo, hi := noteSplitMin, x-noteSplitMin
	if hi < lo {
		return x / 2
	}
	share := min(max(percent, 0), 100)
	return min(max(share/100*x, lo), hi)
}

// noteSplitShare 把拖完之后的宽度换回份额存进 settings。
func noteSplitShare(size, room, grip, keep float32) float32 {
	x := room - grip
	if x < 2*noteSplitMin {
		return keep
	}
	return min(max(size/x*100, 0), 100)
}

// noteImageDrop 把这一列变成图片的落点，并在图真的悬在上面时点亮描边：拖放没有别的
// 反馈，落下去之前人不知道自己会落在哪一格（收不收、收几支在 noteInsertDropped 那
// 一句里）。亮的是描边而不是底色：专注模式已经在光标那一块铺了一层淡底，两叠在一起就
// 看不出谁在说话。
func (nw *Window) noteImageDrop(who string, col ui.Element) {
	p := nw.ink()

	// 1.0 把落下的文件与「正悬在上面」都改成了回调：OnFileDrop 直接递来文件名，
	// OnFileDragOver 递一个 bool，所以悬停态得由宿主记住（旧版是每装配一次问元素要）。
	// 内核只把文件递给了标了落点志的元素，那一句「这一列收文件」仍然不能省。
	hot := nw.dropHot(who)
	col.OnFileDragOver(func(over bool) { hot.Set(over) })
	col.OnFileDrop(func(files []string) {
		hot.Set(false)
		if len(files) > 0 {
			nw.noteInsertDropped(files)
		}
	})
	// 描边跟着那一格走：亮的是描边而不是底色（专注模式已经在光标那一块铺了一层淡底，
	// 两叠在一起就看不出谁在说话），颜色写成取值函数才会在悬停变色时跟上。
	col.Style(style.BorderWidth(1), style.BorderColor(func() style.Color {
		if hot.Get() {
			return p.accent
		}
		return p.hairline
	}))
}

// syncScroll 是双栏那一态的同步滚动。两半的内容高度天然不等（一个标题在编辑那一半
// 是一行，在预览那一半占一大块），所以只能按「这一篇滚过全文的几分之一」对，算式在
// notes.SyncScroll；谁动了谁驱动，跟随的那一半下一帧不再反过来驱动对面。
//
// 1.0 的视图只装配一轮，旧版「每帧对一次」不再成立：预览那一半挂在一个 ui.Effect 上
// 跟着 ScrollState 的读数走（它本身就是信号），编辑那一半只能从 st.OnInput 的
// InputScroll 那一路拿（编辑器没有「刚滚了」的回调，OnInput 是唯一先看到事件的口子）。
func (nw *Window) syncScroll(d *noteDraft) {
	if d == nil || d.state == nil || nw.view.Mode != noteModeSplit {
		return
	}
	ed := d.state
	pv := nw.mdScrollState()
	// Effect 里读到 Y/MaxY 就会被跟踪：预览一滚（或排版把可滚量改了）就再对一次。
	// 它在本轮渲染之后才跑，那时 ScrollArea 已经量得出 MaxY——比旧版在装配前对更准。
	ui.Effect(func() {
		pv.Y()
		pv.MaxY()
		nw.scrollPair(ed)
	})
}

// scrollPair 对一次两半的位置。只在双栏那一态里调（只编辑那一半没有预览可对，
// 只预览那一态没有正在滚的编辑器）。
func (nw *Window) scrollPair(ed *editor.State) {
	if ed == nil || ed.Buffer == nil || nw.view.Mode != noteModeSplit {
		return
	}
	pv := nw.mdScrollState()
	// LineTop(行数) 是全文高度（内核就这么定的），减去看得见的那一截就是还能滚的量。
	edMax := notes.EditorScrollMax(ed.LineTop(ed.Buffer.LineCount()), ed.ViewportHeight())
	pvMax := float64(pv.MaxY())
	edY, pvY := ed.ScrollY(), float64(pv.Y())
	if nw.mdFor != nw.view.Selected {
		// 换了一篇：两个基线是另一篇的，比出来的差没有意义。这一轮按编辑那一半重对一次——
		// 每篇的草稿带着自己的滚动位置，预览得跟到同一处。
		nw.mdFor = nw.view.Selected
		want := notes.SyncScroll(edY, edMax, pvMax)
		pv.ScrollTo(0, float32(want))
		nw.mdEdY, nw.mdPvY = edY, want
		return
	}
	switch notes.ScrollMoved(nw.mdEdY, edY, nw.mdPvY, pvY) {
	case notes.ScrollSideEditor:
		want := notes.SyncScroll(edY, edMax, pvMax)
		pv.ScrollTo(0, float32(want))
		// 基线写成「要滚到的那一个」而不是 pv.Y()：ScrollTo 要下一次排版才落到 Y 上，
		// 抄旧值会让紧跟其后的那一趟 Effect 把这一动当成「预览自己滚了」再推回编辑器。
		nw.mdEdY, nw.mdPvY = edY, want
	case notes.ScrollSidePreview:
		want := notes.SyncScroll(pvY, pvMax, edMax)
		ed.SetScrollY(want)
		nw.mdEdY, nw.mdPvY = want, pvY
	}
}

// viewChanged 把视图状态写回 settings。只在闸门点调用：每帧写会把设置文件变成打字机
// 的日志。笔记本只有一扇窗口，所以这里不再按窗口号存——两台机器两个窗口各看各的那
// 一事，交给「谁在前台看的是同一本」就够了。
func (nw *Window) viewChanged() {
	a := nw.a
	a.saveView(nw.view)
	// 1.0 的视图只装配一轮，view 字段（换篇、折叠、搜索、弹窗）改完必须推一格
	// 才会重装配上屏；旧立即模式每帧自动重读这些字段，如今把「让全体看见」收在
	// 这一个点上，每条手势路都经过这里。
	a.redraw()
}

// viewBodyChanged 只让正文与弹窗那一层重装，左边那一棵不动。换篇是它的主客：
// 树的选中靠 treeChosen / host 那一格票，不必把整列 List 拆掉再建。
func (nw *Window) viewBodyChanged() {
	a := nw.a
	a.saveView(nw.view)
	a.redrawBody()
}

// ---------------------------------------------------------------- 正文那一格的画法

// applyView 把 settings 里那一挡「怎么看」写给编辑器，顺手挂上块手柄、斜杠菜单与就地
// 显示的双链。它在每一帧画正文之前走一次（而不是在事件里）：那几样都是「编辑器当前的
// 样子」，而窗口大小、主题、三态任何一样动了都得重给一遍。
func (nw *Window) applyView(d *noteDraft) {
	v := nw.view
	// 没选中任何一篇就没有草稿（noteDraftOf 对空 ID 返回 nil），而那一列块也就没东西可指：
	// 清掉，别让上一篇的块行号活到下一次选中。
	if d == nil {
		nw.blocks = nil
		return
	}
	st := d.state
	if st == nil || st.Buffer == nil {
		return
	}
	editing := v.Mode != noteModePreview
	// 字号存增量，落回绝对值要加在默认那一档上；限定在 -2..4，老数据里一个手改出来的
	// 99 不该把正文变成一页只能看三个字的东西。
	delta := min(max(v.FontDelta, -2), 4)
	st.Font = editor.Font{Size: noteBaseFont + float32(delta)}
	// 行宽：WrapColumn 只在软换行开着时生效（它限的是「比编辑器宽度更窄的那一档」），
	// 所以软换行一直开着，0 就是按窗口宽度换行。
	st.SoftWrap = true
	st.WrapColumn = max(0, v.Width)
	if !editing {
		// 只预览那一态没有编辑器可画：把上一帧挂上的东西收掉，不然切回编辑态时会看见
		// 一帧旧块的高亮（LineBackgrounds 说的是「设它那一帧的那些行」，不会自己跟着改）。
		st.GutterMarks = nil
		st.OnGutterClick = nil
		st.OnCompletion = nil
		st.OnInput = nil
		st.RenderCompletions = nil
		st.LineBackgrounds = nil
		st.SetLineStyles(nil)
		nw.blocks = nil
		return
	}
	body := st.Buffer.String()
	nw.blocks = notes.Blocks(body)
	nw.blockHandles(st, nw.blocks)
	st.OnCompletion = func(req editor.CompletionRequest) { nw.noteSlashAsk(st, req) }
	st.RenderCompletions = nw.noteRenderCompletions
	// 那一下「/」得自己记下：内核不为它请求补全（见 note_slash.go 开头）。这里只记一句话，
	// 弹菜单留到下一帧——事件那一趟正文里还没有那个斜杠，而判据看的就是「这一行开头是不是
	// 一个斜杠加上过滤串」。
	st.OnInput = func(ev editor.InputEvent) bool {
		// 粘贴板上是图时先落 assets/（ArcMD 同款），别让编辑器只贴空文字。
		if nw.notePasteImage(ev) {
			return true
		}
		if ev.Kind == editor.InputText && ev.Text == "/" {
			nw.slashAsk = true
			// 1.0 的视图不重装配：不推一格的话 applyView 不会再来一遍，slashAsk 就一直
			// 悬着，菜单永远弹不出来（直接调 noteSlashTyped 能过、真打字不出就是这条）。
			nw.a.redraw()
			return false // 不吞：斜杠是人打的字，吞了正文里就留不下那个「我正在过滤」的提示。
		}
		// 表格里的那一下 Tab 归跳格（见 note_table.go）：内核那一本是缩进，而在格子中间缩进
		// 只会把竖线挪歪。其他键一概不接，否则回车、退格这些都得自己重新实现一遍。
		if ev.Kind == editor.InputKeyDown && ev.Key == ui.KeyTab {
			return nw.noteTableTab(st, ev.Mods&ui.Shift != 0)
		}
		return false
	}
	if nw.slashAsk {
		nw.slashAsk = false
		nw.noteSlashTyped(st)
	}
	nw.noteHeadingStyles(st)
	nw.noteFocusBlock(st)
	nw.noteWikiReplacements(st, body)
	if nw.jumpLine >= 0 {
		// 搜索那一排里点的「第 N 行」：切到编辑态之后编辑器才画得出来，所以跳行落在这一帧。
		line := min(nw.jumpLine, max(0, st.Buffer.LineCount()-1))
		st.GoTo(editor.Pos{Line: line, Col: 0})
		st.ScrollTo(line)
		nw.jumpLine = -1
	}
}

// noteHeadingStyles 给标题行换一个字号。这是 liubai「边写边看到格式」里成本最低的那
// 一半：不需要新依赖、不改文本，只把每一行的字体给回去。正文还是那份 markdown，Ctrl+Z
// 照样一次撤掉一整块。
func (nw *Window) noteHeadingStyles(st *editor.State) {
	base := st.Font.Size
	styles := make([]editor.LineStyle, 0, len(nw.blocks))
	for _, b := range nw.blocks {
		if b.Kind != notes.BlockHeading {
			continue
		}
		// 六级递减到正文大小：差得太大一行标题就会撑爆一屏，而小窗口里六行标题就能
		// 把正文顶出去。
		scale := map[int]float32{1: 6, 2: 4, 3: 2, 4: 1, 5: 0, 6: -1}[b.HeadingLevel]
		size := max(base+scale, noteBaseFont-2)
		for line := b.First; line <= b.Last; line++ {
			styles = append(styles, editor.LineStyle{Line: line, Font: editor.Font{Size: size, Weight: 600}})
		}
	}
	st.SetLineStyles(styles)
}

// noteFocusBlock 给光标所在那一块一层淡底。没开专注就把那一列清掉——它是行背景，不
// 清就会一直画在切走之前的那几行上。
func (nw *Window) noteFocusBlock(st *editor.State) {
	p := nw.ink()
	if !nw.view.Focus {
		st.LineBackgrounds = nil
		return
	}
	b, ok := notes.BlockAt(nw.blocks, st.CursorPos().Line)
	if !ok {
		st.LineBackgrounds = nil
		return
	}
	// 一层淡底而不是把其余压暗：后者要把每一行都填一遍颜色，而编辑器已经有行背景这一列，
	// 填满了反而看不出「现在写的是这一块」。
	st.LineBackgrounds = []editor.LineBackground{{First: b.First, Last: b.Last, Color: p.accent.Alpha(0.07)}}
}

// noteWikiReplacements 把编辑态里的 [[某篇]] 就地显示成「某篇」。
//
// 为什么不每帧重算：一次扫描是全文那么多个字节，一篇写了几年的一帧扫一次会把绘制那一
// 趟变成字数的函数。而替身区间随编辑漂移本来就是编辑器的活（它带回来的 r 就是挪过的区间），
// 所以只在正文变了或索引变了时重挂。
func (nw *Window) noteWikiReplacements(st *editor.State, body string) {
	p := nw.ink()
	a := nw.a
	version := st.Buffer.Version()
	if nw.linksSeen == version && nw.linksGen == a.noteGen {
		return
	}
	nw.linksSeen, nw.linksGen = version, a.noteGen
	refs := notes.ParseWikiRefs(body)
	out := make([]editor.Replacement, 0, len(refs))
	for _, ref := range refs {
		id, ok := a.noteLinks.Resolve(ref.Title)
		label := ref.Label
		color := p.accent
		tip := a.trf("Go to the note named %s.", ref.Title)
		if !ok {
			// 认不得的目标换一个颜色：看上去一样而点不动是最难自查的那种坏。标题也不
			// 能少——[[一段手打的字]] 显示成一段手打的字，人就看不出那是个链接。
			color = p.muted
			tip = a.tr("No note has that name yet.")
		}
		size := st.Font.Size
		one := editor.Replacement{
			Start: ref.Start, End: ref.End,
			Text: label, Color: color,
			Width: noteRefWidth(label, size),
			Label: tip,
		}
		if ok {
			one.Interactive = true
			target := id
			one.Content = func(e ui.Element, r editor.Replacement) {
				e.Style(style.Cursor(style.CursorPointer))
				// 族名留空即内核默认，与下面 noteRefStyle 量出来的那一个一致。
				typography.Text(label, typography.TextOptions{Lines: 1,
					Color: color,
					Size:  size})
				e.OnClick(func() {
					nw.noteGoToNote(target)
				})
			}
		}
		out = append(out, one)
	}
	st.SetReplacements(out)
}
