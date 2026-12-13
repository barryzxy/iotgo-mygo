package notebook

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// noteImageDir 是那一篇正文所在的目录，预览读图（markdown.FileImages）的基目录就得是它：
// 附件夹与 .md 平级，而正文自打按「分区 + 目录链」落子目录以后，拿 notes/ 当基目录会让
// 那一篇每一张图都解不出来。没库时给空串，调用方那一步直接跳过而不是指向工作目录。
func (b *Book) noteImageDir(id string) string {
	if b.noteStore == nil {
		return ""
	}
	return b.noteStore.NoteDir(id)
}

// noteClipboardImage 是取剪贴板那一步的缝：测试替换它（跑测试的机器上不一定有剪贴板，
// 更没有一张现成的图），真机上走 mygo.Clipboard。返回空表示剪贴板上没有图。
var noteClipboardImage = func() []byte {
	return mygo.Clipboard.ReadImage()
}

// noteClipboardText 是取剪贴板文字那一步的缝：Ctrl+V 有图又有字时把字让给编辑器
// （办公软件常把表格快照也塞进剪贴板），测试里可一起替掉。
var noteClipboardText = func() string {
	return mygo.Clipboard.ReadText()
}

// noteIsPasteEvent 认编辑器这一下是不是「粘贴」：快捷键 Ctrl/Cmd+V、Shift+Insert，
// 以及菜单栏的 paste / pasteAndMatchStyle（它们先进 OnInput）。
func noteIsPasteEvent(ev editor.InputEvent) bool {
	switch ev.Kind {
	case editor.InputCommand:
		return ev.Text == "paste" || ev.Text == "pasteAndMatchStyle"
	case editor.InputKeyDown:
		switch {
		case ev.Key == ui.KeyV && ev.Mods&(ui.Ctrl|ui.Cmd) != 0 && ev.Mods&(ui.Alt|ui.Shift) == 0:
			return true
		case ev.Key == ui.KeyInsert && ev.Mods&ui.Shift != 0 && ev.Mods&(ui.Ctrl|ui.Cmd|ui.Alt) == 0:
			return true
		}
	}
	return false
}

// notePasteImage 在粘贴时若剪贴板是一张图（且没有可贴的文字），落进 文件名_assets/ 并吞掉
// 事件——否则编辑器只会贴空串或把办公软件的位图快照当「没字」放过。
func (nw *Window) notePasteImage(ev editor.InputEvent) bool {
	if !noteIsPasteEvent(ev) {
		return false
	}
	data := noteClipboardImage()
	if len(data) == 0 {
		return false
	}
	if strings.TrimSpace(noteClipboardText()) != "" {
		return false
	}
	nw.noteInsertImage(data)
	return true
}

// notePickImage 是「选一个文件」那一步的缝，与导出那两条 (pickNoteExportFile) 同一个
// 形状：对话框返回的是列表，这里只要第一个（不开多选）。框上那三句字由调用那头翻好
// 传进来：这一层是给测试替的，它摸不到词条表。
// 过滤器读 notes 那一张表：它与拖进来那一步、与 SniffImage 实际收的那几种同源，以
// 免出现在三份清单里各自长一份。
var notePickImage = func(title, button, filter string, exts []string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:       title,
		ButtonLabel: button,
		Filters:     []mygo.FileFilter{{Name: filter, Extensions: exts}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// pickImage 把那三句话翻好再递进缝里。文字在这一层翻而不是在缝里翻：语言在 Book 手上，
// 而测试替进去的那一个函数不需要知道世界上有中文。
func (b *Book) pickImage() (string, error) {
	return notePickImage(b.tr("Insert Image from a File"), b.tr("Open"), b.tr("Picture"), notes.ImageExts())
}

// noteReadImageFile 读一个人选中或拖进来的图片文件。先看大小再读：一个几百兆的视频被
// 顺手选上时，不该把这一秒变成一次 GB 级的分配——上限正是 notes 包那一个数，报的是同
// 一个错。目录也在这一步挡掉：把文件夹拖进正文区不算错误（人常指望「把整个相册拖进来」
// 能展开），但 Windows 会把 ReadFile 报成“拒绝访问”，那句系统报错人读不懂。
func noteReadImageFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%w: %s is a folder", notes.ErrBadImage, filepath.Base(path))
	}
	if info.Size() > notes.MaxImageBytes {
		return nil, fmt.Errorf("%w: %d bytes over %d", notes.ErrTooLarge, info.Size(), notes.MaxImageBytes)
	}
	return os.ReadFile(path)
}

// noteImageSaid 是三条图片失败的落地处：界面上单说一句人听得懂的，原样的系统报错与
// 那一个尺寸进 devlog。「这张图太大了」与「这不是图」在按钮按下去之后需要的下一步
// 动作不一样（换一张 vs 别贴），所以话术分开；但都不值得为它开一扇弹窗。
func (nw *Window) noteImageSaid(err error) {
	a := nw.a
	switch {
	case errors.Is(err, notes.ErrTooLarge):
		nw.say(a.tr("That image is too large."))
	case errors.Is(err, notes.ErrImageSize):
		nw.say(a.tr("That image is too small, or too wide, to keep here."))
	case errors.Is(err, notes.ErrBadImage):
		nw.say(a.tr("That file is not a picture this notebook can keep."))
	case errors.Is(err, notes.ErrNoRoot):
		nw.say(a.tr("The notebook is not open yet."))
	default:
		nw.say(err.Error())
	}
	a.log(LogWarn, "note image rejected", "error", err)
}

// noteInsertClipboard 走剪贴板那一条路。剪贴板上没图要说一句：按钮按下去没反应与
// 「你刚才复制的不是图」是两个现场，后一句人才知道下一步做什么。
func (nw *Window) noteInsertClipboard() {
	a := nw.a
	data := noteClipboardImage()
	if len(data) == 0 {
		nw.say(a.tr("No image on the clipboard."))
		return
	}
	nw.noteInsertImage(data)
}

// noteInsertFile 走选文件那一条路。人在对话框里按取消不是失败，什么都不说——与导出
// 那两条同一个规矩。
func (nw *Window) noteInsertFile() {
	a := nw.a
	path, err := a.pickImage()
	if err != nil {
		a.log(LogWarn, "note image dialog", "error", err)
		return
	}
	if path == "" {
		return
	}
	data, err := noteReadImageFile(path)
	if err != nil {
		nw.say(err.Error())
		return
	}
	nw.noteInsertImage(data)
}

// noteDraftForInsert 取正在看的那一篇的草稿，取不到就在界面上说一句：三条贴图的路都得
// 先过这一道，写三遍同一句“没选中”迟早会漂移成两句不同的话。
func (nw *Window) noteDraftForInsert() *noteDraft {
	a := nw.a
	d := nw.a.noteDraftOf(nw.view.Selected)
	if d == nil || d.state == nil || d.state.Buffer == nil {
		nw.say(a.tr("No Note Selected"))
		return nil
	}
	return d
}

// notePlaceImage 是三条路共用的后半段：落进这一篇的附件夹 → 把引用插到光标处 → 过
// 闸门把正文写下去。它把错原样交回，由调用方决定怎么说：一张一张按按钮时那一句要说清
// 名目（太大 / 太小 / 不是图 / 库还没开），一次拖进来十几支时只能说个数。
//
// 落点按屏幕上那一个标题算（草稿改过名就用改过的），因为紧接着的 noteFlush 会把那一句
// 标题写进库：两边不同源就会先落错目录再被 renameNoteFile 挪一次，而那条路上正文里的
// 引用要一起改写。
//
// 插完立刻过闸门：放一张图是一个明确的动作，不该等 debounce——存不进去时警告条已经会
// 说那一句，而引用还在正文里，下一次存上就对了（图已经在盘上，引用不会指空）。
func (nw *Window) notePlaceImage(d *noteDraft, data []byte) error {
	a := nw.a
	id := nw.view.Selected
	title := d.title
	if title == "" {
		title = notes.UntitledLabel
	}
	ref, err := notes.SaveImage(a.noteStoreRoot(), a.noteLib, a.o.App, title, id, data)
	if err != nil {
		return err
	}
	d.state.Insert("\n\n" + ref + "\n")
	if !a.noteFlush(id) {
		return nil
	}
	a.redraw()
	return nil
}

// noteInsertImage 是单张那两条路的收尾：失败就说具体那一句。
func (nw *Window) noteInsertImage(data []byte) {
	d := nw.noteDraftForInsert()
	if d == nil {
		return
	}
	if err := nw.notePlaceImage(d, data); err != nil {
		nw.noteImageSaid(err)
	}
}

// noteInsertDropped 走从文件管理器拖进来那一条路。一次可以拖好几支：收下的逐支插进
// 正文，挡在门外的只数一个数——每支各报一次会在拖二十张时刷出二十条同样的话，而人想知道
// 的是“有几支没进去”。
//
// 落在光标处而不是落点那一行：拖放只递文件名过来（ui.Element.DroppedFiles 不给坐标），
// 而编辑器也没有把坐标换成行号的公开口——为这一个动作去算行号不划算，插到光标处与
// 按那个按钮是同一个预期。
func (nw *Window) noteInsertDropped(paths []string) {
	a := nw.a
	d := nw.noteDraftForInsert()
	if d == nil {
		return
	}
	var added, skipped int
	var lastErr error
	for _, p := range paths {
		// 先看名字再开文件：拖进来的一整摞里夹着视频与 .psd 时，不该把它们都读进内存。
		// 收不收最后仍由 SniffImage 按字节定（叫 .png 的文本走到下面会回 ErrBadImage）。
		if !notes.HasImageExt(p) {
			skipped++
			continue
		}
		data, err := noteReadImageFile(p)
		if err == nil {
			err = nw.notePlaceImage(d, data)
		}
		switch {
		case err == nil:
			added++
		case errors.Is(err, notes.ErrBadImage):
			// 不是图与是目录都落在这里：它们需要的下一步动作一样（换一样东西拖）。
			skipped++
		default:
			lastErr = err
		}
	}
	switch {
	case added > 0 && skipped > 0:
		nw.say(a.trf("%d pictures were added, and %d files were skipped.", added, skipped))
	case added == 0 && lastErr != nil:
		// 一张都没进去，而且有个说得出名目的错（太大、库还没开）：那一句比数数有用。
		nw.noteImageSaid(lastErr)
	case added == 0 && skipped > 0:
		nw.say(a.tr("Those files are not pictures this notebook can keep."))
	}
	// 全收下时什么都不说：正文里多了的那几句引用就是回执，与按一次按钮同一张脸。
}
