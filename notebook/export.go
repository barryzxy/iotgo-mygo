package notebook

import (
	"os"
	"strings"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/egoist/mygo"
)

// pickNoteExportFile 是保存对话框那一步的缝：测试替换它，真机上走系统的对话框。
// 整包选项由调用方给：那一个导 .md、这一个导 .zip，把差别压成一个字符串参数迟早会多出
// 一个没人用的档位。
var pickNoteExportFile = func(opts mygo.SaveDialogOptions) (string, error) {
	return mygo.Dialog.Save(opts)
}

// saveDialog 是两条导出共用的那一个对话框形状：标题、默认名、过滤器那一句（已翻）
// 与它的扩展名。默认名只是给人看的一句提示，真正写到哪儿只由人在这个框里选定的那一条
// 路径决定——所以标题里出现什么字符都拼不出一个路径去（洗一遍仍要做，为了让那一句
// 提示像个名字，也为了 zip 里那一层层级）
func (b *Book) saveDialog(title, name, filter, ext string) (string, error) {
	return pickNoteExportFile(mygo.SaveDialogOptions{
		Title:       title,
		DefaultPath: name,
		ButtonLabel: b.tr("Save"),
		Filters:     []mygo.FileFilter{{Name: filter, Extensions: []string{ext}}},
	})
}

// noteScreenLibrary 是「屏幕上那一本」：库的快照加上还没落盘的草稿。两条导出都走它。
//
// 为什么不先 flush 再导（这与 竞品.md §K 那句「导出前先 flush 草稿」不一样，偏差记在
// §11.5）：导出是读，不是写。写库写不进去的时候（警告条那一句正是说的这个），人更要
// 能把自己写的字拿走——那一刻先试一次注定失败的写盘，只会让他连草稿都带不走。屏幕上
// 是什么就导什么，一个字的导出也不该改动画面上任何东西。
//
// 只在点下那一项之后调用，绝不放进绘制那一趟：它要拿每一篇草稿的全文，而每帧拿一份
// 全文拷贝正是这里说过多次的那笔开销。
func (b *Book) noteScreenLibrary() notes.Library {
	return notes.WithDrafts(b.noteLib, b.noteScreenDraft)
}

// noteScreenDraft 是一篇在编辑器里的现值。形状与 noteTreeOptions 里那一个 Draft 同源，
// 只是不带标签：那边要标签是为了搜索，导出不看标签。
func (b *Book) noteScreenDraft(id string) (title, body string, ok bool) {
	d := b.noteDrafts[id]
	if d == nil || d.state == nil || d.state.Buffer == nil {
		return "", "", false
	}
	return d.title, d.state.Buffer.String(), true
}

// exportNoteFile 把此刻选中那一篇导成 .md。默认名走 ExportFilename（标题洗过的样子），
// 落点仍然是人在这一个框里选的那一个。正文由 notes.NoteContent 算：库在磁盘上以后，盘上那
// 一版才是真的，而草稿没落盘时它给的仍是快照那一份。
func (nw *Window) exportNoteFile() {
	nw.exportNoteID(nw.view.Selected)
}

// exportNoteID 导指定那一篇。为什么要按 ID 走而不是复用「选中那一篇」那一条：树上右键的
// 常常不是正在读的一篇，正文只有一份，不能为了导一篇先把读着的顶掉。库里查的是屏幕那一份
// 快照（与工具条那一颗同一个基准），查不到就什么都不做——菜单建出来与按下之间，另一扇窗口
// 可能已经把它删了。
func (nw *Window) exportNoteID(id string) {
	a := nw.a
	n, ok := a.noteScreenLibrary().NoteByID(id)
	if !ok {
		return
	}
	path, err := a.saveDialog(a.tr("Export This Note"), notes.ExportFilename(n.Title), a.tr("Markdown File"), ".md")
	if err != nil || path == "" {
		return
	}
	nw.noteWriteFile(path, []byte(notes.NoteContent(a.noteStoreRoot(), n)), 1)
}

func (nw *Window) exportNoteHTML() {
	nw.exportNoteHTMLID(nw.view.Selected)
}

func (nw *Window) exportNoteHTMLID(id string) {
	a := nw.a
	n, ok := a.noteScreenLibrary().NoteByID(id)
	if !ok {
		return
	}
	base := notes.ExportFilename(n.Title)
	base = strings.TrimSuffix(base, ".md") + ".html"
	path, err := a.saveDialog(a.tr("Export HTML"), base, a.tr("HTML File"), ".html")
	if err != nil || path == "" {
		return
	}
	md := notes.NoteContent(a.noteStoreRoot(), n)
	nw.noteWriteFile(path, []byte(notes.NoteHTML(n.Title, md)), 1)
}

// exportNotePDF 见 pdf_dialog.go：先问页式再落盘。

func (nw *Window) exportNoteDOCX() {
	nw.exportNoteDOCXID(nw.view.Selected)
}

func (nw *Window) exportNoteDOCXID(id string) {
	a := nw.a
	n, ok := a.noteScreenLibrary().NoteByID(id)
	if !ok {
		return
	}
	base := notes.ExportFilename(n.Title)
	base = strings.TrimSuffix(base, ".md") + ".docx"
	path, err := a.saveDialog(a.tr("Export Word"), base, a.tr("Word Document"), ".docx")
	if err != nil || path == "" {
		return
	}
	md := notes.NoteContent(a.noteStoreRoot(), n)
	data, err := notes.NoteDOCX(n.Title, md)
	if err != nil {
		nw.say(err.Error())
		return
	}
	nw.noteWriteFile(path, data, 1)
}

// exportNotebookZip 把整本导成 notes.zip：文件夹层级进路径，同一目录里重名的篇补号。
//
// 空库不开对话框：拿回来一个 22 字节的压缩包只会让人以为里面有什么，而那句「还没写过
// 一篇」在这一扇窗口里说得清。
func (nw *Window) exportNotebookZip() {
	a := nw.a
	lib := a.noteScreenLibrary()
	if len(lib.Notes) == 0 {
		nw.say(a.tr("Nothing to export yet."))
		return
	}
	data, err := notes.LibraryZip(a.noteStoreRoot(), lib)
	if err != nil {
		nw.say(err.Error())
		return
	}
	path, err := a.saveDialog(a.tr("Export the Whole Notebook"), "notes.zip", a.tr("Zip Archive"), ".zip")
	if err != nil || path == "" {
		return
	}
	nw.noteWriteFile(path, data, len(lib.Notes))
}

// noteWriteFile 是两条导出共用的那一步：写盘，成了说导了几篇到哪儿，败了把系统那句
// 原话贴出来（权限、路径不存在、磁盘满了，人需要的就是这个数，不是又一句「失败了」）。
//
// 为什么说在窗口自己那一句话而不是 a.noteWarn：那条警告说的是「库写不进去」，这一条
// 说的是「你选的那个路径写不进去」。混成一句，人就会以为笔记没存上。
func (nw *Window) noteWriteFile(path string, data []byte, count int) {
	a := nw.a
	if err := os.WriteFile(path, data, 0o644); err != nil {
		nw.say(err.Error())
		return
	}
	nw.say(a.trf("Exported %d notes to %s", count, path))
}

// say 留一句给下一帧说出来。
//
// 话留在窗口而不是留在进程上：笔记本与别的浮层共用一屏时，挂在 app 上的那一句会被
// 下一个画它的窗口当成自己的话再说一遍；而只记不抽更是直接丢掉。窗口自己留一份，
// 进这一帧时清掉。
func (nw *Window) say(msg string) {
	nw.toast = msg
	nw.a.redraw()
}

// exportMenu 是工具条右端那一颗：这一篇的 .md，与整本的 notes.zip。
//
// 两个动作放一个菜单而不是并排两颗：两颗按钮各问一次「导到哪儿」，摆在一起就是两条
// 几乎一样的路，而人想要的只是把字拿走。
//
// 两项灰掉的条件都只读库里现成的数（有没有选中、有没有篇），绝不在这里拿草稿全文——
// 它是每帧都要走的一排。trigger 不带 key，这是本项目的惯例：库按钮的交互态在
// 构造期解析，要 key 的是它外面那一行。
func (nw *Window) exportMenu() {
	a := nw.a
	_, hasSel := a.noteLib.NoteByID(nw.view.Selected)
	// 两项各自灰掉：没选中就导不出这一篇，整本空着就导不出 zip。菜单只吃一张数据表，
	// 所以「按下去做什么」按下标存在另一张里，两张同一顺序铺开。
	list := []overlay.MenuItem{
		{Label: a.tr("Export This Note"), Disabled: !hasSel},
		{Label: a.tr("Export HTML"), Disabled: !hasSel},
		{Label: a.tr("Export PDF"), Disabled: !hasSel},
		{Label: a.tr("Export Word"), Disabled: !hasSel},
		{Label: a.tr("Export the Whole Notebook"), Disabled: len(a.noteLib.Notes) == 0},
	}
	acts := []func(){nw.exportNoteFile, nw.exportNoteHTML, nw.exportNotePDF, nw.exportNoteDOCX, nw.exportNotebookZip}
	a.appMenu("note-export-menu", iconBtn("file-output", a.tr("Export"), iconPlain), a.tr("Export"), list, -1, func(i int) {
		if i >= 0 && i < len(acts) {
			acts[i]()
		}
	})
}
