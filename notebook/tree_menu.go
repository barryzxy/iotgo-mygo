package notebook

import (
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// noteRowMenu 是树上那一行的右键菜单：目录行说「这一层要做什么」，笔记行说「这一篇要做
// 什么」。库要的正是这个形状——返回 nil 的那一行根本不挂菜单，空菜单就不会弹出来。
//
// 笔记行也挂：以前只给目录行，理由是「标题就在正文顶上那一格里改，树里再摆一套等于把同一
// 句话讲两遍」。这条论证在「右键点中的常常不是正在读的那一篇」面前站不住：想给角落里那
// 一篇改名或删掉，先要点开它（把没存的正文推过闸门）、再在顶上那一排摸——两趟路换一行菜单。
// 而且钉住、挪层、复制为双链、导出这几件，树里本来就是最短的那条路（拖一层也能挪，菜单是
// 摸不到箭头时的另一条）。
//
// 分区那一行还是不挂：它只是盘上那一段路径的投影，库里没有这一层可改。
//
// 抓的是 ID 而不是这一行：菜单是点开那一瞬才建的，那时屏幕上的行可能已经换了（另一扇
// 窗口刚删过、或列被搜索重排），所以每一条都要回到库里再认一遍，认不出就什么都不做。
func (nw *Window) noteRowMenu(key string) func(m *ui.Menu) {
	row, ok := nw.treeRows[key]
	if !ok || row.IsPartition() {
		return nil
	}
	if row.Folder {
		return func(m *ui.Menu) { nw.folderMenu(m, row) }
	}
	return func(m *ui.Menu) { nw.noteMenu(m, row) }
}

// folderMenu 是目录那一行：在这层新建一篇、在这层下面建一层，然后开合、改名、删层。动作
// 按「先造东西、后动这一层自己」排，中间用分隔线断开，最后那一颗是删。
//
// 每一条都挂 .ID()：菜单在选中之后还会再建一遍（库的文档写明 Chosen 在那一帧汇报），而
// 「展开 / 折叠这一层」那条的文案正对着相反的方向，靠位置加文案认身份会把选择记到别的项上。
func (nw *Window) folderMenu(m *ui.Menu, row notes.Row) {
	a := nw.a
	id := row.ID
	m.Item(a.tr("New Note Here")).ID("note-folder-new-note").OnClick(func() {
		nw.createIn(row)
	})
	m.Item(a.tr("New Subfolder")).ID("note-folder-new-sub").OnClick(func() {
		// 落点是右键点中的那一层，而不是「此刻选中的那一层」：editParent 由 commitName 拿去
		// 当父级，顶上那一颗新建则把它留空，两条读的是同一个弹窗。
		nw.edit, nw.name, nw.editParent, nw.editOpen = "new", "", id, true
		a.redraw()
	})
	m.Separator()
	m.Item(a.tr("Rename Folder")).ID("note-folder-rename").OnClick(func() {
		if f, ok := a.noteLib.FolderByID(id); ok {
			nw.edit, nw.name, nw.editParent, nw.editOpen = id, f.Name, "", true
			a.redraw()
		}
	})
	// 开合挂在行上而不是只留箭头：箭头只有十几 DIP 宽，一层里写了多少篇又看不见，右键摸到
	// 同一行却找不到第二处能折它的地方。文案说的是「按下去会得到什么」，所以塌着那一行写
	// 「展开」，开着的那一行写「折叠」——判断只问 treeOpen，与 enterFolder 同一个口径。
	foldLabel, want := a.tr("Expand This Folder"), true
	if nw.openSet().Has(row.Key) {
		foldLabel, want = a.tr("Collapse This Folder"), false
	}
	m.Item(foldLabel).ID("note-folder-fold").OnClick(func() {
		nw.foldRowAt(row.Key, want)
	})
	m.Separator()
	m.Item(a.tr("Delete Folder")).ID("note-folder-delete").Danger().OnClick(func() {
		// 删到哪一档问在弹窗里（rowDialogs）：这一条只负责把问题问出来。以前答句落在侧栏顶上
		// 那条窄排，得在同一片像素里认出「这一排说的是我刚点的那一层吗」，现在问句自己带着名字。
		nw.askFolder, nw.askOpen = id, true
		a.redraw()
	})
}

// noteMenu 是笔记那一行：改名、钉不钉、挪到哪一层、复制为双链、导出、删。顶上那一排还在
// （它管的是正在读的这篇），这里加的是「不动在读的那一篇就能改掉另一篇」这条路。
func (nw *Window) noteMenu(m *ui.Menu, row notes.Row) {
	a := nw.a
	id := row.ID
	n, ok := a.noteLib.NoteByID(id)
	if !ok {
		return
	}
	m.Item(a.tr("Rename Note")).ID("note-note-rename").OnClick(func() {
		nw.noteEdit, nw.noteName, nw.noteEditOpen = id, n.Title, true
		a.redraw()
	})
	pinLabel := a.tr("Pin Note")
	if n.Pinned {
		pinLabel = a.tr("Unpin Note")
	}
	m.Item(pinLabel).ID("note-note-pin").OnClick(func() {
		a.noteSetPinned(id, !n.Pinned)
		a.redraw()
	})
	// 一层都没有时不挂这一格：子菜单里只剩「不放进目录」一条，而那多半正是它现在的落点，
	// 一排里没有可去之处的菜单比没有菜单更让人以为坏了。
	if opts := nw.folderOptions(); len(opts) > 0 {
		m.Submenu(a.tr("Move to Folder"), func(sm *ui.Menu) {
			// 已在那一层的那一条打个勾、仍然点得着（noteMoveNote 认「原地一挪」直接不收，
			// 省一趟白改 Updated 的写盘）。灰掉反而说不清「它在这儿」与「这儿去不了」。
			sm.Item(a.tr("No Folder")).ID("note-move-").Checked(n.Folder == "").OnClick(func() {
				nw.moveNoteTo(id, "", row.Partition)
			})
			for _, one := range opts {
				sm.Item(one.path).ID("note-move-" + one.id).Checked(n.Folder == one.id).OnClick(func() {
					nw.moveNoteTo(id, one.id, row.Partition)
				})
			}
		})
	}
	// 1.0 的菜单项不再每轮汇报 Chosen()：选中改由 OnClick 在点下的那一刻跑。
	// 还没起标题的那一篇不给拷：双链写的是标题，拷出去一对空方括号贴到哪一篇都不会通。
	// UntitledLabel 也算没起——闸门会把空标题落成那一句占位串，拷回来是一条看着能点、其实
	// 指着「Untitled」这个名字的假链。
	link := m.Item(a.tr("Copy as Link")).ID("note-note-copy").OnClick(func() {
		nw.copyLink = id
		a.redraw()
	})
	link.Disabled(n.Title == "" || n.Title == notes.UntitledLabel)
	link.Tooltip(a.tr("Paste it in another note to link the two."))
	m.Item(a.tr("Export This Note")).ID("note-note-export").OnClick(func() {
		nw.exportNoteID(id)
	})
	m.Separator()
	m.Item(a.tr("Delete Note")).ID("note-note-delete").Danger().OnClick(func() {
		nw.askNote, nw.askNoteOpen = id, true
		a.redraw()
	})
}

// noteChoice 是「移动到目录」那一格里的一层：id 给库用，path 是给人看的那一串（服务器/机房）。
// 两个摆在一个结构里，是因为 FolderPath 每次都要走一遍父链，排序时不想走两趟。
type noteChoice struct {
	id   string
	path string
}

// folderOptions 列可以挪进去的那些层，路径按字典序排好。拿库里的全量而不是树上此刻看得见
// 的行：塌着的那一层下面的行根本不在这一帧的簿子里（见 foldAll 那一段），照行来列会让人
// 发现「明明有这一层，菜单里没有」。父链成环或断掉的那一层 FolderPath 认不出路径，直接
// 跳过：把一层端上去却落不下去，比不列它更糟。当前所在的那一层由调用方打勾，这里不筛掉
// 它——「它就在这儿」正是那一格要说的话。
func (nw *Window) folderOptions() []noteChoice {
	l := nw.a.noteLib
	out := make([]noteChoice, 0, len(l.Folders))
	for _, f := range l.Folders {
		path, ok := notes.FolderPath(l, f.ID)
		if !ok {
			continue
		}
		out = append(out, noteChoice{id: f.ID, path: path})
	}
	// 按路径排而不是按 Order：菜单是一列文字，人找的是「服务器下面那个机房」，父链摊平在
	// 名字里之后，字典序才是眼睛要的顺序。
	slices.SortFunc(out, func(x, y noteChoice) int { return strings.Compare(x.path, y.path) })
	return out
}

// moveNoteTo 从菜单里挪一篇：与拖到某一行上走的是同一条 noteMoveNote（连档一起换，判据在
// 那一头），只是目标来自菜单而不是落点。挪不动（库里没这篇、成环、原地一挪）就什么都不说，
// 与拖放那一路同一个安静。
func (nw *Window) moveNoteTo(id, folder, part string) {
	if !nw.a.noteMoveNote(id, folder, part) {
		return
	}
	// 挪进一层收着的目录，选中了也看不见——「挪好了」与「看得见」在人那里是同一件事，拖放
	// 那一路就是两处都写（见 noteRowDrop 末尾），菜单这一条照同一个样子做。键用 RowKey：
	// 开着分区那一档时同一层在几档下各有一行，裸 ID 只压中最后建的那一行。
	if folder != "" {
		key := notes.RowKey(part, folder)
		nw.openSet().Add(key)
		nw.view.Expanded = noteExpand(nw.view.Expanded, key, true)
	}
	nw.viewChanged()
}

// createIn 右键某一层「在这一层新建一篇」：落点是那一层而不是正看着的那一层。先过闸门
// （与顶上那颗加号同一条规矩——切走这一篇要先把正文落下去，存不进去就不新建）。
func (nw *Window) createIn(row notes.Row) {
	a := nw.a
	v := &nw.view
	if !a.noteFlush(v.Selected) {
		return
	}
	v.Folder = row.ID
	if a.noteNew(v) == "" {
		return
	}
	// 新建的一篇藏在一层收着的目录底下，选中了也看不见——「存好了」与「看得见」在人那里是
	// 同一件事。两份都写，理由与 noteRowDrop 末尾那一段相同：展开态在这一帧里有两个真相，
	// 只写名单会被紧跟在树后面那一趟 keepOpen 覆回「还塌着」。
	nw.openSet().Add(row.Key)
	v.Expanded = noteExpand(v.Expanded, row.Key, true)
	nw.viewChanged()
}

// foldAll 是那两颗「全部展开 / 全部折回」。
//
// 折回简单：名单清空就行，下一帧 syncOpen 会按着「名单里没有它」把 treeOpen 逐项删掉（它
// 只铺这一帧真有的那些行），不必两处各清一遍。盘上那几档也不会被顶开——view.Parts 记着
// 它们已经见过，seedParts 只补真没见过的那一档。
//
// 展开却不能只把这一帧看得见的行写进名单：一层塌着的时候它下面的行根本不在树上，挨个补
// 一笔只能多钻一层。所以这里按「摊一次、把新露出的层记进名单、再摊一次」走到没有新增为止
// ——键只增不减，一轮多一层，一定停得下来。这是按下去那一趟才跑的，日常那一帧仍是一次摊平。
func (nw *Window) foldAll(open bool) {
	v := &nw.view
	if !open {
		v.Expanded = nil
		nw.viewChanged()
		return
	}
	set := noteExpandedSet(v.Expanded)
	probe := *v
	for {
		list := noteKeyList(set)
		probe.Expanded = list
		before := len(set)
		for _, row := range notes.Flatten(nw.a.noteLib, nw.a.noteTreeOptions(&probe)) {
			// 只记有孩子的那些层：空层写进名单只是给 settings 添一条按不动的键（它哪天
			// 有了孩子，那一行的箭头自己会回来）。
			if row.Folder && row.Kids {
				set[row.Key] = true
			}
		}
		if len(set) == before {
			// 这一轮没再露出新层，list 已经是全开那一份，不必再排一次。
			v.Expanded = list
			break
		}
	}
	nw.viewChanged()
}
