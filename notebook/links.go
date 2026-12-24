package notebook

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// noteOpenLink handles link clicks inside the markdown preview. HTTP(S) and
// mailto links open externally; anchors scroll (handled by markdown.View
// internally); anything else is ignored.
//
// 1.0.0-beta.15 起这个回调要回布尔：true 表示这一条已由它处理，false 才让视图去做
// 内建回退（滚 #锚点、开 http/https/mailto、其余忽略）。这里恒回 true，因为 beta.14
// 的 follow 是「OnLink 非空即独占」——回 false 等于在升级后凭空多出一次内建动作：
// 那一条 #锚点会被内建再滚一次，一个自造协议可能被 SafeToOpen 放行到系统里。
//
// 双链那两式是 RenderLinks 写进去的（iotgo-note:<id> 与 iotgo-missing:<标题>）：前者
// 直接跳那一篇，后者只能说到「没有」为止——真正那一句「就这个名字新建一篇」要留成
// 一个能答的动作，因为一条点击只有一次机会，而建一篇是他的内容决定。
func (nw *Window) noteOpenLink(url string) bool {
	a := nw.a
	if strings.HasPrefix(url, "#") {
		// 滚到那一锚：markdown.Options.Anchor 要的是取值函数，所以锚点住在信号里。
		nw.noteAnchor(url)
		return true
	}
	if strings.HasPrefix(url, notes.NoteLinkScheme) {
		nw.noteGoToNote(strings.TrimPrefix(url, notes.NoteLinkScheme))
		return true
	}
	if strings.HasPrefix(url, notes.MissingLinkScheme) {
		title, ok := notes.DecodeMissingTitle(strings.TrimPrefix(url, notes.MissingLinkScheme))
		if !ok {
			return true
		}
		nw.missing = title
		nw.toast = a.tr("That note has no match.")
		nw.a.redraw()
		return true
	}
	// 现场那两式（@从站 / #寄存器）归宿主判：它们不去库里的一篇，而是把另一扇窗口
	// 翻到那一页上，说出去的是一句「落到了哪里」。接得住就到此为止；那一句仍由这一扇
	// 窗口说——宿主只交回文字，toast 画在哪一格是窗口自己的事。
	if a.o.Refs.Open != nil {
		if handled, toast := a.o.Refs.Open(url); handled {
			nw.toast = toast
			a.redraw()
			return true
		}
	}
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") ||
		strings.HasPrefix(url, "mailto:") {
		mygo.Shell.OpenExternal(url)
	}
	return true
}

// noteRefStyle 是双链替身量字用的那一个字体描述，必须与落笔那一边同源：可点的那支走
// typography.Text(TextOptions{})，族名留空即内核默认；不可点的那支由编辑器用 st.Font 画，
// 而 st.Font 也只有 Size。上一版量字写死 monospace，等宽字形比默认字形宽，替身槽位按量出来
// 的宽度留，右边就多出一截空、点击区也跟着错位。
func noteRefStyle(size float32) style.Attr {
	return style.FontSize(size)
}

// noteRefWidth 量一段替身要多宽。ShapeText 的几何方法在哪一个 goroutine 上都能调，
// 而这里只在一帧里量几次（替身不重挂就不重量）。
func noteRefWidth(label string, size float32) float32 {
	if label == "" {
		return 0
	}
	return ui.ShapeText(label, noteRefStyle(size), 0).Width + 2
}

// ---------------------------------------------------------------- 双链、大纲与安全网

// noteGoToNote 跳到那一篇，返回有没有跳成。切走这一篇先过闸门：两个 surface 各留一份
// 没存的草稿是这个功能最不能坏的地方（与树里点一行同一条规矩）。
func (nw *Window) noteGoToNote(id string) bool {
	a := nw.a
	v := &nw.view
	n, ok := a.noteLib.NoteByID(id)
	if !ok {
		return false
	}
	if id == v.Selected {
		return true
	}
	if !a.noteFlush(v.Selected) {
		return false
	}
	v.Selected = id
	v.Folder = n.Folder
	// 从最里那一层往上把整条链展开：只展开直接父层的话，那一层自己收着时选中项在树
	// 里还是看不见。三十层是护栏——parent 由程序写，正常到不了根，而手改过的 json 能造出一个环。
	for at, guard := n.Folder, 0; at != "" && guard < 30; guard++ {
		v.Expanded = noteExpand(v.Expanded, at, true)
		f, has := a.noteLib.FolderByID(at)
		if !has {
			break
		}
		at = f.Parent
	}
	nw.missing = ""
	nw.viewChanged()
	return true
}

// noteCreateMissing 就那个名字新建一篇。断链点不通只算说了一半：写下 [[某篇]] 的那一
// 刻，人心里清楚要的是哪一篇，只是它还不存在——所以给他一篇标题已经填好的空白，而不是
// 替他去猜库里哪一篇像。
func (nw *Window) noteCreateMissing(title string) {
	a := nw.a
	if title == "" || !a.noteFlush(nw.view.Selected) {
		return
	}
	// noteNew 直接把选中改成新建那一篇（它要的就是这个），所以先闸门后新建。
	if a.noteNew(&nw.view) == "" {
		return
	}
	// 新建的一篇在这一刻还没有草稿（noteDraftOf 是画正文那一格时才建的），所以这里必须走
	// noteDraftOf 而不是直接查表：查表拿到 nil，那一句标题就白填了——界面上仍是一篇 Untitled。
	if d := a.noteDraftOf(nw.view.Selected); d != nil {
		d.title = title
	}
	nw.missing = ""
	nw.viewChanged()
}

// noteJumpTo 是大纲那一行被按下要走的路线：只预览那一态交给 markdown.View 的锚点（它
// 自己滚到那一个标题），编辑与分栏那一态把光标送过去再滚到位——后者不动锚点，因为编辑
// 那一半没有锚点可滚，而双栏那一态预览会跟着编辑那一半走（见 syncScroll）。
func (nw *Window) noteJumpTo(one notes.OutlineItem) {
	a := nw.a
	if nw.view.Mode == noteModePreview {
		nw.noteAnchor("#" + one.Slug)
		return
	}
	d := a.noteDrafts[nw.view.Selected]
	if d == nil || d.state == nil || d.state.Buffer == nil {
		return
	}
	line := min(one.Line, max(0, d.state.Buffer.LineCount()-1))
	d.state.GoTo(editor.Pos{Line: line, Col: 0})
	d.state.ScrollTo(line)
}

// noteChip 是「谁引用了我」那一排里的一枚：点它跳到那一篇。它不是一枚 badge——badge 不
// 能点，而那一排存在的理由就是跳过去。
//
// 1.0 不再每轮汇报 Clicked()：那一跳改由调用方给的 onPick 在点下时跑。
func (nw *Window) noteChip(key, label, tip string, onPick func()) {
	p := nw.ink()

	chip := ui.Row().Key(key).Style(style.Cursor(style.CursorPointer), style.Background(p.sidebar), style.BorderColor(p.hairline), style.BorderWidth(1), style.Radius(8), style.Padding(1, 6), style.NoShrink(true), style.Align(style.Center), style.Gap(3))
	icon.View(icon.Must("link-2")).Style(style.Shrink(0), style.TextColor(p.muted), style.Height(10), style.Width(10))
	typography.Text(label, typography.TextOptions{Color: p.text,
		Size: 10.5}).Style(style.MaxWidth(140), style.SingleLine(true), style.Ellipsis(dash))
	if tip != "" {
		overlay.RichTooltip(chip, "", tip)
	}
	chip.OnClick(onPick)
}

// linkRow 是标题下面那一排反向链接：谁写了 [[这一篇]]。它算的是「此刻的库 + 此刻的草稿」
// （noteIndexLibrary），所以人刚打完一句引用就能在这看见，不必等落盘。
func (nw *Window) linkRow() {
	a := nw.a
	p := nw.ink()
	id := nw.view.Selected
	if id == "" {
		return
	}
	got := notes.Backlinks(a.noteIndexLibrary(), id)
	// 同一篇可能在正文里被链好几次：那一排说的是「谁引用了我」，所以按来源篇去重，
	// 而「链了几处」由底下那一句说。两处算法都来自 notes.Backlinks，不再各扫一遍。
	seen := make(map[string]bool, len(got))
	from := make([]notes.Backlink, 0, len(got))
	for _, one := range got {
		if one.FromID == id || seen[one.FromID] {
			continue
		}
		seen[one.FromID] = true
		from = append(from, one)
	}
	if len(from) == 0 {
		return
	}
	ui.Row().Key("note-backlinks").Style(style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(4)).Children(func() {
		icon.View(icon.Must("link-2")).Style(style.Shrink(0), style.TextColor(p.faint), style.Height(11), style.Width(11))
		typography.Text(a.trf("%d notes link to it.", len(from)), typography.TextOptions{Color: p.muted,
			Size: 10.5}).Style(style.Shrink(0))
		for i, one := range from {
			if i >= noteChipLimit {
				typography.Text(a.trf("Only the first %d backlinks are listed.", noteChipLimit), typography.TextOptions{Color: p.faint,
					Size: 10.5}).Style(style.Shrink(0))
				break
			}
			title := one.FromTitle
			if title == "" {
				title = a.tr("Untitled")
			}
			tip := one.Snippet
			if tip == "" {
				tip = a.trf("It links to this note at line %d.", one.Line+1)
			}
			nw.noteChip("note-backlink-"+strconv.Itoa(i), title, tip, func() {
				nw.noteGoToNote(one.FromID)
			})
		}
	})
}

// linkCount 是状态那一行右边那一句：这一篇链出去几处、其中几处指不到任何一篇。断链要说
// 得显眼：盘上那几支 .md 是共享的，别人改了标题、删了那一篇，这边只会留下一条点不通的
// 引用——静默显示成一行加方括号的文字是最难自查的那种坏。
func (nw *Window) linkCount() {
	p := nw.ink()
	a := nw.a
	id := nw.view.Selected
	if id == "" {
		return
	}
	broken := a.noteBrokenHere(id)
	refs := 0
	if d := a.noteDrafts[id]; d != nil {
		refs = len(d.links)
	}
	switch {
	case broken > 0:
		one := ui.Row().Key("note-broken").Style(style.NoShrink(true), style.Align(style.Center), style.Gap(4))
		icon.View(icon.Must("circle-slash")).Style(style.Shrink(0), style.TextColor(style.Palette.Warning), style.Height(11), style.Width(11))
		typography.Text(a.trf("%d links in this note have no note to go to.", broken), typography.TextOptions{Color: style.Palette.Warning,
			Size: 11}).Style(style.Shrink(0))
		overlay.RichTooltip(one, "", a.tr("Rename or write that note, and it will link again."))
	case refs > 0:
		typography.Text(a.trf("%d links out of this note.", refs), typography.TextOptions{Color: p.faint,
			Size: 11}).Style(style.Shrink(0))
	}
}

// restoreRow 是上一次退出时没存下来的那一版正文。它不替人做决定：接回会把现在屏幕上
// 的字整篇换掉（可 Ctrl+Z），丢弃连盘上那支一起抹——两个动作都是按出来的，没有哪个
// 会自己发生。
func (nw *Window) restoreRow(d *noteDraft) {
	c := ui.Current()
	a := nw.a
	if d == nil || d.restore == "" {
		return
	}
	p := nw.ink()
	ui.Row().Key("note-restore").Style(style.BorderColor(style.Palette.
		Warning.Alpha(0.4)), style.BorderWidth(1), style.Background(style.Palette.
		Warning.Alpha(0.10)), style.Radius(4), style.Padding(4, 8), style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(6)).
		Children(func() {
			icon.View(icon.Must("file-clock")).Style(style.Shrink(0), style.TextColor(style.Palette.Warning), style.Height(12), style.Width(12))
			when := a.tr("an earlier session")
			if !d.drafted.IsZero() {
				when = a.ago(d.drafted, c.Now())
			}
			typography.Text(a.trf("There is an unsaved edit from %s.", when), typography.TextOptions{Color: p.text,
				Size: 11}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis(dash))
			textBtn(a.tr("Rejoin"), button.ButtonSolid).OnClick(func() {
				a.noteJoinRestore(nw.view.Selected)
			})
			discard := labeledBtn("trash", a.tr("Discard"), button.ButtonOutline)
			overlay.RichTooltip(discard, "", a.tr("Keep what is on the screen and forget the saved copy."))
			discard.OnClick(func() {
				a.noteDiscardRestore(nw.view.Selected)
			})
		})
}

// missingRow 是那句「没有叫这个的笔记」与它下面那一个动作。它挂在点击那一次上而不是
// 常驻：一条断链可能只是随手写的占位，天天问他要不要建一篇就成了噪音。
func (nw *Window) missingRow() {
	a := nw.a
	if nw.missing == "" {
		return
	}
	p := nw.ink()
	ui.Row().Key("note-missing").Style(style.BorderColor(p.hairline), style.BorderWidth(1), style.Background(p.sidebar), style.Radius(4), style.Padding(4, 8), style.NoShrink(true), style.Overflow(style.Clip), style.Align(style.Center), style.Gap(6)).
		Children(func() {
			icon.View(icon.Must("unlink")).Style(style.Shrink(0), style.TextColor(style.Palette.Warning), style.Height(12), style.Width(12))
			typography.Text(a.trf("No note is named %s.", nw.missing), typography.TextOptions{Color: p.text,
				Size: 11}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis(dash))
			labeledBtn("plus", a.tr("Create it"), button.ButtonSolid).OnClick(func() {
				nw.noteCreateMissing(nw.missing)
			})
			labeledBtn("x", a.tr("Never mind"), button.ButtonOutline).OnClick(func() {
				nw.missing = ""
				a.redraw()
			})
		})
}

// noteLinkPreview 是鼠标停在双链上那一张小卡：标题、首行摘要、有几篇引用了它。它只在
// 指针停住那一下被调（TooltipBase 的规矩），所以「有几篇引用了它」那一句里的扫描放在
// 填充函数里而不是外面——Preview 本身是每篇文档排版时每个链接都要问一次的。
func (nw *Window) noteLinkPreview(dest string) func(tip ui.Element) {
	// 颜色在外层就抽出来：填充函数是指针停住那一刻才跑的，能在这一趟定下的别推到那一趟。
	a := nw.a
	p := nw.ink()
	var id, title, body string
	broken := false
	switch {
	case strings.HasPrefix(dest, notes.NoteLinkScheme):
		id = strings.TrimPrefix(dest, notes.NoteLinkScheme)
		n, ok := a.noteLib.NoteByID(id)
		if !ok {
			// 索引里有而库里没有：那是断链刚被另一台机器修好的那一瞬，不画一张假卡。
			return nil
		}
		title, body = n.Title, n.Body
	case strings.HasPrefix(dest, notes.MissingLinkScheme):
		got, ok := notes.DecodeMissingTitle(strings.TrimPrefix(dest, notes.MissingLinkScheme))
		if !ok {
			return nil
		}
		title, broken = got, true
	default:
		// 双链以外那两式（@ / #）的小卡归宿主：本包不知道一台从站的卡该列什么。
		// 没接就是没有卡，链接本身也仍然不当链接画（见 notesView 那一段）。
		if a.o.Refs.Preview != nil {
			return a.o.Refs.Preview(dest)
		}
		return nil
	}
	if title == "" {
		title = a.tr("Untitled")
	}
	lines := noteExcerpt(body)
	return func(tip ui.Element) {
		tip.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface), style.MaxWidth(280), style.Radius(6), style.Padding(theme.InsetBar.Pad()), style.Gap(3), style.Direction(style.Vertical))
		tip.Children(func() {
			typography.Text(title, typography.TextOptions{Size: 12}).Style(style.FontWeight(style.Bold), style.TextColor(p.text), style.SingleLine(true), style.Ellipsis(dash))
			if broken {
				typography.Text(a.tr("No note has that name yet."), typography.TextOptions{Color: style.Palette.Warning,
					Size: 11})
				typography.Text(a.tr("Click it to create one with that title."), typography.TextOptions{Color: p.faint,
					Size: 10.5})
				return
			}
			if lines != "" {
				typography.Text(lines, typography.TextOptions{Color: p.muted,
					Size: 11})
			}
			count := len(notes.Backlinks(a.noteIndexLibrary(), id))
			if count > 0 {
				typography.Text(a.trf("%d notes link to it.", count), typography.TextOptions{Color: p.faint,
					Size: 10.5})
			}
		})
	}
}

// noteExcerpt 取正文里第一处像样的文字做小卡的摘要：跳过标题、围栏、引用、表格与空行，
// 那几样在一张小卡里只会挤掉真正要说的那一句。按 rune 截：半个汉字在卡里画出来是一个
// 替换字符，看着像是数据坏了。
func noteExcerpt(body string) string {
	const want = 90
	inFence := false
	for _, line := range strings.Split(body, "\n") {
		text := strings.TrimSpace(line)
		if strings.HasPrefix(text, "```") || strings.HasPrefix(text, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence || text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ">") ||
			strings.HasPrefix(text, "|") || strings.HasPrefix(text, "---") {
			continue
		}
		text = strings.TrimLeft(text, "-*+0123456789.)[ ] ")
		if text == "" {
			continue
		}
		runes := []rune(text)
		if len(runes) > want {
			return string(runes[:want]) + dash
		}
		return text
	}
	return ""
}
