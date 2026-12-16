package notebook

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui/editor"
)

// noteDraft 是一篇在编辑器里的那一份。saved 记上一次落盘时 Buffer.Version()：
// 比版本号比全文便宜，而每帧拿一份全文拷贝正是弹窗那一段代码的开销所在。
type noteDraft struct {
	title string
	tags  []string
	state *editor.State

	saved     uint64 // 上一次落盘时 Buffer.Version()
	seen      uint64 // 上一帧看到的版本号，用来认出「这一帧还在打字」
	seenTitle string // 上一帧看到的标题：改标题与改正文算同一件事「有人在写」
	changed   time.Time
	drafted   time.Time // 上一次往盘上丢草稿的时刻（与自动保存同一个节拍，不再加定时器）

	// links 是这一篇引用了谁（小写标题）：反向链接那一排在只改了标题、正文还没落盘时
	// 也要跟着变，否则人写完一句 [[某篇]] 却看不见它出现在「谁引用了我」里。
	links map[string]bool
	// restore 是从盘上接回来的那一版没存下来的正文（见 notes.DraftRecord）。只在
	// 第一次进到这一篇时并进 buffer，并完就清空：它是「上次崩之前写的」，不是「现在
	// 屏上的」，留着会让下一次接回把已经存好的字盖掉。
	restore string
}

// ---------------------------------------------------------------- 库的工作副本

// noteDraftOf 拿一篇的草稿，没有就从库里那一篇建一份。空 ID 返回 nil：还没选中任何
// 一篇时，正文那一格画的是「先选一篇」那句话，不是另一个人的撤销历史。
func (b *Book) noteDraftOf(id string) *noteDraft {
	if id == "" {
		return nil
	}
	if d, ok := b.noteDrafts[id]; ok {
		return d
	}
	n, ok := b.noteLib.NoteByID(id)
	if !ok {
		return nil
	}
	if b.noteDrafts == nil {
		b.noteDrafts = map[string]*noteDraft{}
	}
	buf := editor.NewBuffer(n.Body)
	// 笔记写的是 markdown，就给内核那份 markdown 语言：# 与 ** 与围栏代码块从此有
	// 颜色，代码块里的字也跟着它自己的语言着色。
	buf.SetLanguage(editor.LanguageNamed("markdown"))
	buf.MarkSaved()
	d := &noteDraft{
		title: n.Title,
		tags:  append([]string(nil), n.Tags...),
		state: &editor.State{
			Buffer:      buf,
			LineNumbers: editor.LineNumbersOff,
			SoftWrap:    true,
			// 一篇空笔记得说一句从这里开始写什么，否则那是一个谁也不敢下笔的白框。
			Placeholder: b.tr("Write in Markdown. Headings, lists, tables and > [!NOTE] all show in the preview."),
			Label:       b.tr("Note Text"),
		},
		// 基线给零值：它是「上一帧见过什么」，与落盘无关，建草稿时对齐一次就够。
		seen: buf.Version(),
	}
	// 行距宿主挑了才写：内核默认那一款（1.5）配 13 DIP 等宽字并不错，只是各支侧栏
	// 标签自己的字号更小，同一倍数摆在一起就显得正文松。只在建草稿时给一次而不是
	// 每帧覆盖：State 是那一格的长期状态，重复写等于假装它会变。
	if b.o.EditorLineHeight > 0 {
		d.state.LineHeight = b.o.EditorLineHeight
	}
	d.links = noteRefSet(n.Body)
	// 上一次退出时留在这里的那一版未存正文。从名单里拿掉再挂到草稿上：一份恢复只能
	// 被回答一次（接回或丢弃），重开这一篇不该再看一次同一个提问。
	if rec, has := b.noteRestores[id]; has {
		d.restore = rec.Text
		d.drafted = rec.UpdatedAt
		delete(b.noteRestores, id)
	}
	b.noteDrafts[id] = d
	return d
}

// noteDraftDirty 问一篇有没有没落盘的内容。版本号为零（没绑定数据库、或纯单测里
// 那些直接改快照的操作）就当干净，免得每次切笔记都去重写一遍库。
func (b *Book) noteDraftDirty(id string) bool {
	d := b.noteDrafts[id]
	if d == nil || d.state == nil || d.state.Buffer == nil {
		return false
	}
	n, ok := b.noteLib.NoteByID(id)
	if !ok {
		return true
	}
	return d.state.Buffer.Version() != d.saved || d.title != n.Title || !slices.Equal(d.tags, n.Tags)
}

// noteFlush 是闸门：把草稿写回库并落盘。存不进去就返回 false，调用方那一步（切到
// 另一篇、换三态、关掉笔记本）就不做——「照样切过去，草稿丢了算了」是不能接受的，因为
// 那正是人以为还有下一篇要看、结果发现自己刚写的半句没了的那一条。
func (b *Book) noteFlush(id string) bool {
	if id == "" || !b.noteDraftDirty(id) {
		return true
	}
	d := b.noteDrafts[id]
	body := d.state.Buffer.String()
	newTitle := d.title
	rewrote := 0
	if newTitle == "" {
		// 标题留空不是错误，但库里要有一句可认的话：树里那行不能是空白。
		newTitle = notes.UntitledLabel
	}
	ok := b.notesWrite(func(lib notes.Library) notes.Library {
		out := lib
		if n, has := out.NoteByID(id); has && n.Body != body {
			out = notes.SetBody(out, id, body, time.Now())
		}
		if n, has := out.NoteByID(id); has && n.Title != newTitle {
			// 改标题要连着把全库指向旧标题的那几处 [[旧标题]] 改写。双链写的是标题而不是
			// ID（文件拷走仍读得懂），所以不跟着改写就等于把全库的引用在改名那一秒变成断链——
			// 那是这个功能最容易坏、又最难怪到用户头上的行为。歧义（还有别的篇顶着旧标
			// 题）时那边返回 0 不写：宁可留一条看得见、点得通的断链。
			out, rewrote = notes.RewriteLinksForRename(out, id, n.Title, newTitle, time.Now())
			out = notes.SetTitle(out, id, newTitle, time.Now())
		}
		if n, has := out.NoteByID(id); has && !slices.Equal(n.Tags, d.tags) {
			out = notes.SetTags(out, id, d.tags, time.Now())
		}
		return out
	})
	if !ok {
		return false
	}
	// 落盘成功后以库里那一份为准：另一个窗口可能在这会儿改了同一篇，那最后一笔为准，
	// 而基线必须是刚写进去的这一版，否则下一次比版本号会说「还有没存的东西」。改动
	// 没落到库上（内容与库里一致）时这几行同样把基线钉对，不会让它一直自称脏。
	if n, has := b.noteLib.NoteByID(id); has {
		d.title = n.Title
		d.tags = append([]string(nil), n.Tags...)
	}
	d.saved = d.state.Buffer.Version()
	d.seen = d.saved
	d.seenTitle = d.title
	d.changed = time.Time{}
	d.links = noteRefSet(body)
	// 存上了就不能再留那一版未存的正文：接回一个已经落盘的旧版本只会把刚存好的字盖掉。
	b.noteDropDraftFile(id)
	d.restore = ""
	if rewrote > 0 && b.noteWin != nil {
		b.noteWin.toast = b.trf("%d notes that linked to it were rewritten.", rewrote)
	}
	return true
}

// noteAutosave 两步一起走：先记下「谁还在写」，再看谁已经停下满 debounce 该落盘。
//
// 这一条如今只是兜底：rev 变化时跑一次，接住那些没有编辑器可跟踪的改动（改标签、把接回的
// 正文并进 buffer、别的窗口动了同一篇）。手正在敲的那一篇由 followText 直接接——见下。
func (b *Book) noteAutosave(now time.Time) {
	b.noteMarkTyping(now)
	b.noteSaveIdle(now)
}

// noteMarkTyping 只更新基线：哪一篇的版本号或标题动了，就把「最后一次有人在写」记成 now。
//
// 为什么与落盘拆开：noteDebounce 量的是「停下多久」，而基线必须由改动的那一刻写下。以前这两
// 件在同一趟里做，而那趟只在 rev 变化时跑——1.0 的视图只装配一轮，打字既不推 rev 也不再每帧
// 重画正文（旧注释说的「编辑器光标本身就一直在要帧」不再成立），于是一直写下去基线根本没人记，
// 自动保存形同不存在：写满一整篇而盘上还是空的那一版。
func (b *Book) noteMarkTyping(now time.Time) {
	for _, d := range b.noteDrafts {
		if d.state == nil || d.state.Buffer == nil {
			continue
		}
		// 只比版本号与标题：每帧拿一份全文拷贝正是弹窗那一段代码的开销所在。
		v := d.state.Buffer.Version()
		if v != d.seen || d.title != d.seenTitle {
			d.seen, d.seenTitle, d.changed = v, d.title, now
		}
	}
}

// noteSaveIdle 到点检查：停下满 noteDebounce 的那一篇落盘。真存了东西就推一格——状态栏那句
// 「还没存 / 几点存的」、左边的树与反向链接都读的是库里那一版，不推就各自停在旧话。
//
// 存不进去（只读的盘、写坏的库）时不再自己重排定时器：那一条路会变成每 300ms 重试一次写盘，
// 而失败通常不会因为重试消失。那一版先留在 .drafts/ 里，下一次手势走 rev 时再试。
func (b *Book) noteSaveIdle(now time.Time) {
	flushed := false
	for id, d := range b.noteDrafts {
		if d.state == nil || d.state.Buffer == nil {
			continue
		}
		if d.changed.IsZero() || now.Sub(d.changed) < noteDebounce {
			continue
		}
		if !b.noteDraftDirty(id) {
			d.changed = time.Time{}
			continue
		}
		b.noteFlush(id)
		flushed = true
		if b.noteDraftDirty(id) {
			// flush 没把它存进库（写盘失败、或那一支是只读的）：把这一版留在 .drafts/ 里。
			// 与自动保存同一个节拍，不再加一个定时器——这一趟本来就在帧的时钟上跑。
			b.noteKeepDraft(id, now)
		}
	}
	if flushed {
		b.redraw()
	}
}

// noteKeepDraft 把一版还没存进库的正文丢到盘上。它只在落盘失败这一条路上走：存上了
// 就地删掉（noteFlush 尾部），没存上才留——一个永远存不进去的只读文件正好需要这一版，
// 而人不该因为盘上写不进去就连同自己刚写的字一起没掉。
func (b *Book) noteKeepDraft(id string, now time.Time) {
	root := b.noteStoreRoot()
	d := b.noteDrafts[id]
	if root == "" || d == nil || d.state == nil || d.state.Buffer == nil {
		return
	}
	if !d.drafted.IsZero() && now.Sub(d.drafted) < noteDebounce {
		return
	}
	// 不论写成写坏都把节拍记下来：失败的那一条路本来每帧都会重试 flush，不能再每帧
	// 重试一次写盘；而超限的那一版重试一百次也不会变成不超限。
	d.drafted = now
	if err := notes.SaveDraft(root, id, notes.DraftRecord{Text: d.state.Buffer.String(), UpdatedAt: now, Window: b.o.App}); err != nil {
		b.log(LogWarn, "note draft not kept", "dir", b.draftsDirOf(root), "error", err)
	}
}

// noteDropDraftFile 抹掉一篇在盘上的草稿。只在正文真的落库之后调用——在那之前抹掉
// 就是拿一份可恢复的副本换一句「存上了」的安心感。
func (b *Book) noteDropDraftFile(id string) {
	root := b.noteStoreRoot()
	if root == "" || id == "" {
		return
	}
	if err := notes.DropDraft(root, id); err != nil {
		b.log(LogWarn, "note draft not removed", "dir", b.draftsDirOf(root), "error", err)
	}
}

// noteJoinRestore 把接回来的那一版整篇换进 buffer。走 Edit 而不是 Reset：前者在撤销
// 链上留一笔，人接错了还能 Ctrl+Z 回到刚才那一句；后者会把他之前写的整段从历史上抹掉。
// 只改 buffer 不直接写库：接下来还是自动保存与闸门那两条路，两处各写一份早晚飘开。
func (b *Book) noteJoinRestore(id string) bool {
	d := b.noteDrafts[id]
	if d == nil || d.state == nil || d.state.Buffer == nil || d.restore == "" {
		return false
	}
	buf := d.state.Buffer
	buf.Edit(editor.Edit{Start: 0, End: buf.Len(), Text: d.restore})
	d.restore = ""
	b.redraw()
	return true
}

// noteDiscardRestore 回答「丢弃」：连盘上那一支一起抹掉，否则下一次启动又问一遍同一件事。
func (b *Book) noteDiscardRestore(id string) {
	if d := b.noteDrafts[id]; d != nil {
		d.restore = ""
	}
	b.noteDropDraftFile(id)
	b.redraw()
}
