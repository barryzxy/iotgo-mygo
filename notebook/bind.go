package notebook

import (
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// notesBind 是第一次开笔记本时那一次读库：共享目录里还没有索引时就顺手跑两条一次性
// 迁移，把旧的全局笔记与配置档上那些 notes 接成库里的篇。
//
// 为什么不在应用启动时做：迁移要读配置档，而配置档要等服务起来；另外没人用过笔记
// 就不该为它多读一次盘。失败只报一次，因为每帧都会走到这里。
//
// 本 app 旧的那一键（note_library，正文内联在 KV 里）在这一趟里并进共享库：共享目录
// 优先，那一键从此只是迁移源（下面 notesAdoptLegacy）。顺序不能反过来——先读本 app 的
// 旧库会把另一个 app 已经写进共享库的那几十篇看成「我们没有」。
func (b *Book) notesBind() error {
	if b.noteStore == nil {
		b.noteStore = notes.NewStore(b.noteDir(), b.o.App)
	}
	if b.noteReady {
		return nil
	}
	lib, err := b.noteStore.Load(b.notesMigration())
	if err != nil {
		return err
	}
	lib = b.notesAdoptLegacy(lib)
	if b.noteDrafts == nil {
		b.noteDrafts = map[string]*noteDraft{}
	}
	b.noteLib = lib
	b.noteReady = true
	// 首次绑定顺手种一篇「更新说明」；种过或库里已经有笔记就直接翻 flag（见 note_seed.go）。
	b.noteSeedRelease()
	b.noteTakeRestores()
	b.noteReindex()
	b.noteScanParts()
	b.noteDiskSaid(b.noteStore.TakeEvents())
	return nil
}

// notesRefresh 是这一扇窗口重新回到台前时读一次盘：另一个 app（或外部编辑器）写的字
// 从这条路进来。库还没绑成时无所谓——notesBind 自己会读一次。
func (b *Book) notesRefresh() {
	if !b.noteReady || b.noteStore == nil {
		return
	}
	lib, err := b.noteStore.Refresh()
	if err != nil {
		b.noteFail(err)
		return
	}
	b.noteLib = lib
	b.notePrune(lib)
	b.noteTakeRestores()
	b.noteReindex()
	b.noteScanParts()
	b.noteDiskSaid(b.noteStore.TakeEvents())
}

// noteIndexLibrary 是给双链算式的那一份库：把还没落盘的草稿算进去。不这么做就会有
// 「人刚写完一句 [[某篇]]，而『谁引用了我』那一排说他没引用」这种当场就能看见的错位
// ——草稿是这篇笔记现在真正的样子，索引里那一份只是上一次落盘留下的。
func (b *Book) noteIndexLibrary() notes.Library {
	return notes.WithDrafts(b.noteLib, func(id string) (string, string, bool) {
		d := b.noteDrafts[id]
		if d == nil || d.state == nil || d.state.Buffer == nil {
			return "", "", false
		}
		return d.title, d.state.Buffer.String(), true
	})
}

// noteReindex 重建标题索引与断链名单。只在读库、写盘、切态这些点上走，不进绘制那一趟：
// 一帧几千次字符串扫描换不来任何新信息，因为库在帧与帧之间不会自己变。
func (b *Book) noteReindex() {
	lib := b.noteIndexLibrary()
	b.noteLinks = notes.BuildLinks(lib)
	b.noteBroken = notes.BrokenLinks(lib, b.noteLinks)
	b.noteGen++
	for _, d := range b.noteDrafts {
		if d.state != nil && d.state.Buffer != nil {
			d.links = noteRefSet(d.state.Buffer.String())
		}
	}
}

// noteRefSet 列一篇正文里引用了谁（已规范成小写标题）。草稿带着它，是为了「这一篇引用
// 了几处、其中几处没对上」那一句在字还没落盘时就说得出，而不是等下一次 flush 之后。
func noteRefSet(body string) map[string]bool {
	refs := notes.ParseWikiRefs(body)
	if len(refs) == 0 {
		return nil
	}
	set := make(map[string]bool, len(refs))
	for _, ref := range refs {
		set[strings.ToLower(strings.TrimSpace(ref.Title))] = true
	}
	return set
}

// noteBrokenHere 数这一篇自己有几处引用找不到对应的笔记。拿整本的断链名单按 FromID 筛，
// 而不是再扫一遍正文：两处算法不一致比多算一遍便宜得多。
func (b *Book) noteBrokenHere(id string) int {
	n := 0
	for _, b := range b.noteBroken {
		if b.FromID == id {
			n++
		}
	}
	return n
}

// noteTakeRestores 把这一次读库接到的未存草稿拿到 app 上。Store 那边只在 Load 里读
// 一次（TakeDrafts 取走即清），所以这一句必须紧跟在读库后面；Refresh 那一趟没有新东西
// 可接，但走同一条路比多记一个「什么时候才该拿」便宜。
func (b *Book) noteTakeRestores() {
	if b.noteStore == nil {
		return
	}
	got := b.noteStore.TakeDrafts()
	if len(got) == 0 {
		return
	}
	if b.noteRestores == nil {
		b.noteRestores = got
		return
	}
	for id, rec := range got {
		b.noteRestores[id] = rec
	}
}

// noteStoreRoot 是共享库那个目录。还没绑定过（纯引擎单测里那些直接构造的 app）就返回
// 空串：notes 包把空 root 读成「只在内存里算」，导出仍然给得出快照里那些字。
func (b *Book) noteStoreRoot() string {
	if b.noteStore == nil {
		return ""
	}
	return b.noteStore.Root()
}

// noteScanParts 刷新盘上分区名单（notes/ 下面第一层目录）。跟着每一次读盘与写盘走：
// 读盘那头接住别人（文件管理器、另一个 app）新添的目录，写盘这头接住 ensureFolderDirs
// 刚落下的那几层——都发生在这一趟里，绘制那一趟只读缓存，不去 stat 磁盘。
func (b *Book) noteScanParts() {
	b.noteParts = notes.DiskPartitions(b.noteStoreRoot())
}

// noteLibrary 拿当前那份库快照。读不回（没绑定数据库、或库坏了）就返回上一次那一份
// 并把原因留给警告条说一句：笔记本要能继续画，操作员要能把自己写的字拿走。
func (b *Book) noteLibrary() notes.Library {
	if err := b.notesBind(); err != nil {
		b.noteFail(err)
		return b.noteLib
	}
	return b.noteLib
}

// notesWrite 是一次结构操作的那一个 commit：改快照、落盘、以库里回来的那一份为准
// 更新快照。校验在写之前（notes.Store.Save 里头），所以失败时屏幕上还是旧的那一份，
// 不会留下「界面说没存上、库其实半新半旧」的现场。
func (b *Book) notesWrite(mut func(notes.Library) notes.Library) bool {
	if err := b.notesBind(); err != nil {
		b.noteFail(err)
		return false
	}
	next := mut(b.noteLib.Clone())
	saved, err := b.noteStore.Save(next)
	if err != nil {
		b.noteFail(err)
		return false
	}
	b.noteLib = saved
	// 草稿的 tags 基线跟着库对齐：d.tags 除了 flush 尾部这一处没有别的编辑点（唯一
	// 真相就是库里的 tags），而结构操作（换档、挪层）改的正是篇身上的结构标签——
	// 不对齐的话草稿里那份快照就成了「别人写的旧值」：noteDraftDirty 从此自称脏，
	// 下一次自动保存的 flush 会用 SetTags 把刚写进去的那一笔盖回去（编辑中的篇
	// 拖去另一档分区，来源标签会弹回旧档）。标题不回抄：标题框实时写 d.title，
	// 用户可能正打着一个还没存的名字。
	for id, d := range b.noteDrafts {
		if n, ok := saved.NoteByID(id); ok {
			d.tags = append([]string(nil), n.Tags...)
		}
	}
	b.notePrune(saved)
	b.noteReindex()
	b.noteScanParts()
	b.noteSavedAt = time.Now()
	// 这一次写盘在磁盘那一侧看见了什么（冲突留了恢复副本、有篇的文件被外部删了）也要
	// 当场说：人不该在保存成功之后还以为两版已经合一了——另一版只留在了目录里。
	b.noteDiskSaid(b.noteStore.TakeEvents())
	return true
}

// notePrune 把库里已经没有的篇的草稿丢掉：留下的话，那篇的正文与撤销历史会一直占
// 着内存，而且下一次同名 ID 出现时会把旧内容当「没落盘的改动」写回去。
func (b *Book) notePrune(lib notes.Library) {
	for id := range b.noteDrafts {
		if _, ok := lib.NoteByID(id); !ok {
			delete(b.noteDrafts, id)
		}
	}
}

// ---------------------------------------------------------------- 草稿
