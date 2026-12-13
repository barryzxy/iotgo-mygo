package notebook

import (
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// noteCopyText 是写剪贴板那一步的缝：测试替换它——真剪贴板是整台机器共享的，跑一趟测试
// 就把人刚拷的东西顶掉了。
var noteCopyText = func(s string) { c := ui.Current(); c.WriteClipboard(s) }

// takeCopiedLink 把在菜单里点的那一篇写成 [[标题]] 放进剪贴板。为什么不在回调里直接写：
// 库给那一格的签名只有 *ui.Menu，写剪贴板要的是这一帧的上下文，而跨帧抓住 c 是红线（元素与
// 上下文只在当前这一轮绘制里有效），所以只攒一个 ID，下一帧在视图里补这一下。
func (nw *Window) takeCopiedLink() {
	a := nw.a
	if nw.copyLink == "" {
		return
	}
	id := nw.copyLink
	nw.copyLink = ""
	n, ok := nw.a.noteLib.NoteByID(id)
	if !ok || n.Title == "" || n.Title == notes.UntitledLabel {
		return
	}
	// 双链的写法与正文里那一条规矩一致（notes.InsertWikiRef 拼的就是这个形状）：标题而不是
	// ID，文件拷到别的机器上仍读得懂。标题里带 ]] 的那一种病态写法不在这里兜——树里那一行
	// 本来就点不开它。
	noteCopyText("[[" + n.Title + "]]")
	nw.say(a.trf("Copied the link to %s.", n.Title))
}

// openNote 是树里点中一篇：先过闸门再切选中。目录那一行不走这一条（enterFolder 管
// 那一半），未保存的正文过不了 noteFlush 就整次不改，光标下一帧按 view.Selected 复位。
func (nw *Window) openNote(id string) {
	if id == "" || id == nw.view.Selected {
		return
	}
	if !nw.a.noteFlush(nw.view.Selected) {
		return
	}
	nw.view.Selected = id
	nw.missing = ""
	// 光标先写到树上那一格：左边不重装，靠 host(chosen) 的票把强调色挪过来。
	nw.treeChosen = nw.treeKeys[id]
	nw.viewBodyChanged()
}

// enterFolder 点了一层：选中它，并把开合翻过去。这一层同时是新建的落点，所以点一下
// 既要能看见里面，也要能在这里落一篇。
//
// 库回调过来的是行身份 notes.Row.Key，不是库 ID：分区那一档开着时同一层目录在几个
// 分区下各有一行，只有键能说清点的是哪一行。所以这里先查这一帧的簿子拿回那一行——
// 查不到就什么都不做（宁可这一击没反应，也不能把 view.Folder 写成一个库里没有的 ID）。
//
// 分区那一行不当新建的落点：v.Folder 只认库里的目录（chosenFolder 拿 FolderByID 校
// 验），把分区名写进去会叫那一层「发虚」归零，反把人此刻看着的目录顶回根上。分区只是
// 盘上那一段路径的投影，点它只为开合看里面有什么。
//
// 只翻这一帧那一份集合（1.0 的 ui.Set[string]），名单同时同步一笔：1.0 视图不逐帧
// 重装配，若只翻集合、等画完那次的 keepOpen 抄回，下一趟装配的 syncOpen 会先按旧名单
// 把它 Add 回来，折那一半被名单回滚。名单仍只有 keepOpen 一个落盘的写入者，这里写的
// 是内存里的那一份，两处写同一个值不打架。
func (nw *Window) enterFolder(key string) {
	row, ok := nw.treeRows[key]
	if !ok {
		return
	}
	if !row.IsPartition() {
		nw.view.Folder = row.ID
	}
	// 「现在开着没」只问 treeOpen：syncOpen 在这一帧画之前刚按名单铺过一遍，连老名单里
	// 那串裸 ID 也认成了这一行的键。翻完由 keepOpen 抄回，裸 ID 那条就此退场。
	if nw.openSet().Has(key) {
		nw.openSet().Delete(key)
		nw.view.setExpanded(row.Key, false)
	} else {
		nw.openSet().Add(key)
		nw.view.setExpanded(row.Key, true)
	}
	// 翻完自己推一格：库把行的动作放在点击上（拖动不会误触发），宿主接手后
	// 要自己把折叠后的树重摊一遍。
	nw.viewChanged()
}

// deleteNote 摘掉一篇：草稿随库没了（notesWrite 落盘后 prune）。只有删的正是正在读的那一
// 篇才把视图退回根上——树上右键常常点的是角落里另一篇，跟着清选中等于把人正写着的那一屏
// 一起撤掉，那是比没删成更让人恼火的结果。
func (nw *Window) deleteNote(id string) {
	a := nw.a
	v := &nw.view
	delete(a.noteDrafts, id)
	if !a.noteDeleteNote(id) {
		return
	}
	if v.Selected == id {
		v.Selected = ""
		v.Folder = ""
	}
	// 删成之后把那一问收干净：弹窗自己会关灯，但目标得由这里清掉，否则下一帧又会拿同一
	// 个 ID 去库里问，问不到才收——白闪一扇已经没意义的弹窗。
	nw.askNote, nw.askNoteOpen = "", false
	nw.viewChanged()
}

// deleteFolder 删一层然把视图退回根上：选中的篇若在被删的那一支里，库里已经没它了，
// 正文那一格自会退回「先选一篇」那一句。
func (nw *Window) deleteFolder(id string, cascade bool) {
	if !nw.a.noteDeleteFolder(id, cascade) {
		return
	}
	if nw.view.Folder == id {
		nw.view.Folder = ""
	}
	nw.askFolder, nw.askOpen = "", false
	nw.viewChanged()
}
