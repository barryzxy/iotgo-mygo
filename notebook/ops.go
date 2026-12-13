package notebook

import (
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// noteMissingFile 问一篇的正文文件是不是不在了。只给「有没有」：界面上要说的就这一句，
// 而哪一篇不见了逐篇去 stat 是一帧几十次——整本的数由 Events.Missing 在警告条那一句里说。
// 没库（纯单测、没解析出数据目录）时答「在」：那一路根本没有盘可对照。从来没写过盘的
// 一篇（External 空）也不报：它不是丢了，是还没存过。
func (b *Book) noteMissingFile(id string) bool {
	if b.noteStore == nil || b.noteStore.Root() == "" || id == "" {
		return false
	}
	n, ok := b.noteLib.NoteByID(id)
	if !ok || (n.External == "" && n.Origin == "") {
		return false
	}
	return !b.noteStore.HasFile(id)
}

// chosenFolder 是人此刻点着的那一层目录，库里已经没有它了就不算。为什么要在读的
// 时候校验而不是只在 settings 里读回来那一次：库是共享的一本，另一扇窗口（或另一个
// app）把那一层删了，这里还留着它的 ID——noteNew 会把新写一篇丢进一个不存在的位置，
// 树里再也翻不到它，人只当是「按了加号没反应」；那两颗目录动作也会亮着等一次永远
// 落不下去的点击。所以发虚的那一个 ID 直接归零，两处读到的就都是「真的有这一层」。
func (b *Book) chosenFolder(v *View) string {
	if v.Folder == "" {
		return ""
	}
	if _, ok := b.noteLib.FolderByID(v.Folder); !ok {
		v.Folder = ""
		return ""
	}
	return v.Folder
}

// noteNew 在当前的文件夹下新建一篇并选中它。落点用 chosenFolder：那是人正看着的那一层
// （树上最后打开的那一层），所以这里不需要再猜，而它得先过 chosenFolder 那一道校验。
func (b *Book) noteNew(v *View) string {
	id := notes.NewID()
	now := time.Now()
	folder := b.chosenFolder(v)
	if !b.notesWrite(func(l notes.Library) notes.Library {
		next, n := notes.NewNote(l, folder, now)
		if n.ID != "" {
			id = n.ID
			// 新建的一篇要写上本 app 的来源：共享库里看不出这句话是在哪里写下的，比
			// 没有这句话更麻烦。别人的笔记不经过这一条（SetAppSource 只补没来源的那一篇）。
			next = notes.SetAppSource(next, id, b.o.App, now)
		}
		return next
	}) {
		return ""
	}
	v.Selected = id
	if folder != "" {
		v.Expanded = noteExpand(v.Expanded, folder, true)
	}
	return id
}

// notePoint 把笔记本的视图指到刚写好的那一篇上：开着的那一扇窗口立刻看见它，
// 没开时也存进设置，人下一次打开就直接停在这一篇。
//
// 为什么连落点那一层一起展开、并把「正看着的那一层」也换过去：新建的一篇藏在一层
// 收着的目录底下，选中了也看不见——「存好了」与「看得见」在人那里是同一件事。
//
// 为什么不借 noteNew：那一条写的是当前那一层、什么都不问，而且只建空的一篇等人然
// 后写正文；这里这一篇的正文在写进来之前就已经算好了（见 term_note.go）。
func (b *Book) notePoint(id, folder string) {
	if id == "" {
		return
	}
	nw := b.noteWin
	v := b.loadView()
	if nw != nil {
		v = nw.view
	}
	v.Selected = id
	v.Folder = folder
	if folder != "" {
		v.Expanded = noteExpand(v.Expanded, folder, true)
	}
	if nw != nil {
		nw.view = v
	}
	b.saveView(v)
}

// noteNewFolder 建一个文件夹；名字空或落点不存在时返回 false 并让调用方说一句。
func (b *Book) noteNewFolder(parent, name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	id := notes.NewID()
	if !b.notesWrite(func(l notes.Library) notes.Library {
		next, f := notes.NewFolder(l, parent, name, time.Now())
		if f.ID != "" {
			id = f.ID
		}
		return next
	}) {
		return ""
	}
	return id
}

// noteRenameFolder 改一层的名；空名当作没改。
func (b *Book) noteRenameFolder(id, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	return b.notesWrite(func(l notes.Library) notes.Library {
		return notes.RenameFolder(l, id, name)
	})
}

// noteRenameNote 从树里改一篇的标题。走的是 noteFlush 那一条改标题的路，不是
// notes.RenameNote：双链写的是标题而不是 ID（文件拷走仍读得懂），不连着把全库指向旧标题
// 的那几处 [[旧标题]] 改写，改名那一秒就把全库引用变成断链——那是这个功能最容易坏、又最
// 难怪到用户头上的行为。歧义（还有别的篇顶着旧标题）时 RewriteLinksForRename 返回 0 不写，
// 宁可留一条看得见、点得通的断链。
func (b *Book) noteRenameNote(id, title string) bool {
	title = strings.TrimSpace(title)
	if title == "" {
		return false
	}
	n, ok := b.noteLib.NoteByID(id)
	if !ok || n.Title == title {
		return false
	}
	if !b.notesWrite(func(l notes.Library) notes.Library {
		out, _ := notes.RewriteLinksForRename(l, id, n.Title, title, time.Now())
		return notes.SetTitle(out, id, title, time.Now())
	}) {
		return false
	}
	// 正在读的那一篇要是就是它，草稿里那句标题必须跟着换：noteDraftDirty 比的是「草稿标题 vs
	// 库里标题」，不补这一笔，下一趟闸门会拿旧标题一比说「改了」，把这次改名连同刚改写好的
	// 全库引用一起倒回去。
	if d := b.noteDrafts[id]; d != nil {
		d.title = title
	}
	return true
}

// noteDeleteNote 摘掉一篇，连着草稿一起（notePrune 在 notesWrite 里做）。盘上那一支
// 未存的正文也一起抹：篇都不在了，接回它只会得到一篇谁也认不出来的草稿。
func (b *Book) noteDeleteNote(id string) bool {
	delete(b.noteRestores, id)
	if !b.notesWrite(func(l notes.Library) notes.Library {
		return notes.DeleteNotes(l, []string{id})
	}) {
		return false
	}
	b.noteDropDraftFile(id)
	return true
}

// noteSetPartition 把一篇拖进另一档分区（notes/ 下面另一层真目录）。先拿快照问一次
// SetPartition 的 ok：同档重复拖放、目标是左栏目录落成的那一层，那一头都会拒，而拒了
// 就不该跑一趟写盘（白改一次 Updated，还会惊动另一个窗口）。
// 落盘那一步搬的是文件（notes.relocateMoved 排在收孤儿之前），所以这里只管索引。
func (b *Book) noteSetPartition(id, part string) bool {
	if _, ok := notes.SetPartition(b.noteLib, id, part, time.Now()); !ok {
		return false
	}
	return b.notesWrite(func(l notes.Library) notes.Library {
		// 基准可能是另一个窗口刚写的那一版，再问一次：它说不用搬就原样交回（那一路
		// SetPartition 返回的是传进去的库本身）。
		next, _ := notes.SetPartition(l, id, part, time.Now())
		return next
	})
}

// noteMoveNote 把一篇挪进另一层目录，顺带按那一行站在哪一档把档也改过去：目录行本身是
// 挂在某一档分区下面的，只改层不改档会得到「层在新父层下面、文件还躺在旧目录里」——盘上
// 那一段路径与索引说的不是同一件事。
//
// 顺序不能倒：SetPartition 判「是不是已经在这一档」用的是它当时看到的目录链（chainHead），
// 先把层换了，它算出来的链才是新父链下面的那一条，该不该动档一问就准。反过来先改档，改的
// 是旧父链的那一段，挪完层之后档又对不上了。
//
// 与 noteSetPartition 同一个讲究：先拿快照问一次，原地一拖（层没变、档也没变）直接不收，
// 省一趟写盘（白改一次 Updated 会惊动另一个窗口）。档那一问借的是 SetPartition 自己的 ok
// ——它判的正是「现在是不是已经站在这档上」，在这里复述一遍 partitionOf 那三级判据迟早分家。
func (b *Book) noteMoveNote(id, folder, part string) bool {
	n, ok := b.noteLib.NoteByID(id)
	if !ok {
		return false
	}
	if _, movesPartition := notes.SetPartition(b.noteLib, id, part, time.Now()); !movesPartition && n.Folder == folder {
		return false
	}
	if _, ok := notes.MoveNote(b.noteLib, id, folder, "", false); !ok {
		return false
	}
	return b.notesWrite(func(l notes.Library) notes.Library {
		next, ok := notes.MoveNote(l, id, folder, "", false)
		if !ok {
			return l
		}
		if again, ok := notes.SetPartition(next, id, part, time.Now()); ok {
			next = again
		}
		return next
	})
}

// noteMoveFolder 把一层挂到另一层下面。parent 是目标那一行代表的层，"" 是那层的父级——
// 分区那一行不往这里走（一层目录不属于任何一档，见 noteRowTakes）。成环与塞进子孙由
// notes.MoveFolder 自己拒，快照那一次只是提前把「根本落不下去」的一拖挡在写盘之前。
func (b *Book) noteMoveFolder(id, parent string) bool {
	if _, ok := notes.MoveFolder(b.noteLib, id, parent, "", false); !ok {
		return false
	}
	return b.notesWrite(func(l notes.Library) notes.Library {
		next, _ := notes.MoveFolder(l, id, parent, "", false)
		return next
	})
}

// noteSetPinned 钉住或摘下：树里那一行与标题那一行都说同一件事，所以放在这一档而不
// 是视图里。
func (b *Book) noteSetPinned(id string, pinned bool) bool {
	return b.notesWrite(func(l notes.Library) notes.Library {
		return notes.SetPinned(l, id, pinned)
	})
}

// noteDeleteFolder 删一层：cascade 是「连累全部」，否则子文件夹与笔记上移一层。
// 删掉的篇要连着删草稿，所以走 notesWrite（它在落盘后 prune）。
func (b *Book) noteDeleteFolder(id string, cascade bool) bool {
	return b.notesWrite(func(l notes.Library) notes.Library {
		// 级联那一档 RemoveFolder 自己会把摘掉的篇一起摘掉，草稿由 notesWrite 落盘后
		// 的 notePrune 收尾：那边按「库里还有没有这个 ID」判，比在这里再数一遍可靠。
		return notes.RemoveFolder(l, id, cascade, time.Now())
	})
}
