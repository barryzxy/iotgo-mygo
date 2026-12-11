package notebook

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rowDialogs 是树上那一行右键叫出来的四扇弹窗：改层名、删层、改篇名、删篇。它们都画在整扇
// 窗口这一层而不是侧栏那条窄排里——右键点的是某一行的名字，回答却出现在几百 DIP 之上，眼睛
// 得在两处来回对；而那一列一折起来（NoTree）整块还不画，名字改到一半误触开关就丢了。
//
// 用库的件而不是自绘：改名走 RenameDialog（它把焦点与 Enter 都管了，字少也正是它那一格），
// 删层走 Modal 自带给 Footer——要答的是三挡而不是两挡，只摘这一层与连里面全删是两件不同的事，
// 压成一棵「确认」按钮就会替人做错。删篇走 DangerDialog：它只有「删」与「不删」两答，正是
// 那一句的形状，危险那一颗仍然是实心 + 文字，不只靠颜色。
func (nw *Window) rowDialogs() {
	// 库自己会把那一位拨下去（点蒙层、Escape、右上那颗），这里只负责把没人应答的目标收掉。
	// 收之前先认一次提交：弹窗只在按下提交那一路把草稿写回 nw.name / nw.noteName，取消与
	// Escape 都不写，所以「关上时名字和库里的不一样」就是真改了。只认那棵按钮的一下会
	// 漏掉键盘——Enter 提交时它不走（库的 ask 把两路合成一次提交，只告诉宿主窗口关了）。
	a := nw.a

	if nw.edit != "" && !nw.editOpen {
		if nw.nameSubmitted() {
			nw.commitName()
		}
		nw.edit, nw.editParent = "", ""
	}
	if nw.noteEdit != "" && !nw.noteEditOpen {
		if nw.noteSubmitted() {
			nw.commitNoteTitle()
		}
		nw.noteEdit, nw.noteName = "", ""
	}
	if nw.askFolder != "" && !nw.askOpen {
		nw.askFolder = ""
	}
	if nw.askNote != "" && !nw.askNoteOpen {
		nw.askNote = ""
	}
	if nw.edit != "" {
		title := a.tr("Rename Folder")
		if nw.edit == "new" {
			title = a.tr("New Folder")
		}
		rename, _ := overlay.RenameDialog(title, &nw.name, &nw.editOpen,
			overlay.RenameDialogOptions{Label: a.tr("Folder Name"), Cancel: a.tr("Cancel"), Save: a.tr("Save"),
				// 提交那一路由库当场报（1.0 视图不重装配，装配头部的差推导不会再有第二跑）：
				// 名字已落到 nw.name，这里直接落库、收目标；取消与 Escape 不走这一条。
				Submitted: func() {
					nw.commitName()
					nw.edit, nw.editParent, nw.editOpen = "", "", false
				},
				// 收起那一路（取消/Escape/蒙层）也要约一轮装配：顶部的差推导才有机会把
				// 没人应答的目标收掉。只推帧不清目标——提交那一路也会经过 Closed，先后
				// 顺序交给 watch 的实现，这里碰目标会与 Submitted 抢写 nw.edit。
				Closed: a.bumpLater})
		rename.Key("note-folder-rename")
	}
	if nw.noteEdit != "" {
		// 另一扇窗口可能已经把它删了：认不出来的那一篇不该还留着一扇问「改它标题吗」的弹窗。
		if _, found := a.noteLib.NoteByID(nw.noteEdit); !found {
			nw.noteEdit, nw.noteEditOpen = "", false
		} else {
			send, _ := overlay.RenameDialog(a.tr("Rename Note"), &nw.noteName, &nw.noteEditOpen,
				overlay.RenameDialogOptions{Label: a.tr("Note Title"), Cancel: a.tr("Cancel"), Save: a.tr("Save"),
					Submitted: func() {
						nw.commitNoteTitle()
						nw.noteEdit, nw.noteName, nw.noteEditOpen = "", "", false
					},
					Closed: a.bumpLater})
			send.Key("note-note-rename")
		}
	}
	if nw.askFolder != "" {
		// 另一扇窗口可能已经把它删了：认不出来的那一层不该还留着一扇问「删它吗」的弹窗，
		// 按下去什么也不做的那一颗比没有更让人以为坏了。
		f, found := a.noteLib.FolderByID(nw.askFolder)
		if !found {
			nw.askFolder, nw.askOpen = "", false
		} else {
			overlay.Modal(a.tr("Delete this folder?"), &nw.askOpen,
				overlay.ModalOptions{Close: a.tr("Cancel"), Closed: a.bumpLater, Footer: func() {
					ui.Row().Style(style.Gap(6), style.Justify(style.End), style.Width(style.Fill)).Children(func() {
						textBtn(a.tr("Only This Layer"), button.ButtonSoft).OnClick(func() {
							nw.deleteFolder(nw.askFolder, false)
						})
						textBtn(a.tr("Everything Inside"), button.ButtonSolid).OnClick(func() {
							nw.deleteFolder(nw.askFolder, true)
						})
					})
				}}, func() {
					// 问句里带上是哪一层：弹窗是居中的，离树有一段距离，只看「删除这个目录？」就得
					// 回头去对右键点的是哪一行，那正是这条问答最容易出错的地方。
					typography.Text(a.trf("Folder %q: only this layer lifts the notes up one level, everything inside takes them along.", f.Name),
						typography.TextOptions{Color: style.Palette.TextMuted})
				}).Key("note-folder-delete")
		}
	}
	if nw.askNote == "" {
		return
	}
	n, found := a.noteLib.NoteByID(nw.askNote)
	if !found {
		nw.askNote, nw.askNoteOpen = "", false
		return
	}
	// 标题里带的是哪一篇：正文只有一份，删掉的篇连草稿一起没，问错对象是这一条最贵的错。
	// 「按下了删除」写成库的 Confirmed 回调：库的注释明说那一棵的 OnClick 只有一个槽位，
	// 宿主再链一次会把它顶掉；Confirmed 仍在库把 *open 拨灭之前跑，与旧版「同一帧认」同义。
	root, _ := overlay.DangerDialog(a.trf("Delete %s", n.Title),
		a.tr("Delete this note? Its text cannot be got back."), &nw.askNoteOpen,
		overlay.DangerDialogOptions{Cancel: a.tr("Cancel"), Confirm: a.tr("Delete"), Closed: a.bumpLater, Confirmed: func() {
			nw.deleteNote(nw.askNote)
		}})
	root.Key("note-note-delete")
}

// noteSubmitted 认一次「那扇改标题弹窗是提交了，不是被关掉的」：与 nameSubmitted 同一条
// 路数——库里那一版的标题与弹窗草稿不一样才算真改了。库里已经没有它（另一扇窗口删了）时
// 不当作提交，弹窗那一头会自己把目标收掉。
func (nw *Window) noteSubmitted() bool {
	n, ok := nw.a.noteLib.NoteByID(nw.noteEdit)
	return ok && strings.TrimSpace(nw.noteName) != "" && n.Title != nw.noteName
}

// commitNoteTitle 把弹窗那一格的标题写回那一篇。改的是「那一篇」而不是「正在读的那一篇」，
// 所以不碰 view.Selected：树上右键常常点的就是另一篇。
func (nw *Window) commitNoteTitle() {
	if !nw.a.noteRenameNote(nw.noteEdit, nw.noteName) {
		return
	}
	nw.viewChanged()
}

// nameSubmitted 认一次「那扇改名弹窗是提交了，不是被关掉的」：库的弹窗只在提交那一路把草稿
// 写回 nw.name，取消、Escape、点蒙层都不动它，所以拿它与库里的当前名字比一次就分得开。
// 新建那一格库里还没有它，比的是「有没有起出名字」。
func (nw *Window) nameSubmitted() bool {
	if nw.edit == "new" {
		return nw.name != ""
	}
	f, ok := nw.a.noteLib.FolderByID(nw.edit)
	return ok && f.Name != nw.name
}

// commitName 把弹窗那一格的名字落成一次库操作：新建或改名都只在闸门点上写盘。草稿在弹窗
// 自己那一份里，提交时才写回 nw.name，所以这里读到的就是它。
func (nw *Window) commitName() {
	a := nw.a
	v := &nw.view
	name := nw.name
	if nw.edit == "new" {
		// 新层的落点也过 chosenFolder 那一道校验：发虚的那一层当根处理，而不是把新层挂到
		// 一个已经不存在的父亲底下——那样它和它里面的篇一起从树上消失。右键某一层新建子目录
		// 时落点是那一层（editParent），它同样要过这一道校验：菜单建出来与按下之间，另一扇
		// 窗口可能已经把它删了。
		parent := nw.editParent
		if parent == "" {
			parent = a.chosenFolder(v)
		} else if _, ok := a.noteLib.FolderByID(parent); !ok {
			parent = ""
		}
		if id := a.noteNewFolder(parent, name); id != "" {
			v.Expanded = noteExpand(v.Expanded, parent, true)
			v.Folder = id
		}
	} else if !a.noteRenameFolder(nw.edit, name) {
		return
	}
	nw.edit = ""
	nw.editOpen = false
	nw.viewChanged()
}
