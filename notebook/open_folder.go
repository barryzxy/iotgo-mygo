package notebook

import (
	"os"
	"path/filepath"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pickNoteOpenFolder is the open-directory seam (tests replace it).
var pickNoteOpenFolder = func(opts mygo.OpenDialogOptions) ([]string, error) {
	return mygo.Dialog.Open(opts)
}

// openLocalFolderButton sits next to Reveal: pick an external directory, then ask
// whether to copy it into the library root or mount it in place.
func (nw *Window) openLocalFolderButton() {
	p := nw.ink()
	a := nw.a
	btn := iconBtn("folder-input", a.tr("Open Local Folder"), iconPlain).Style(style.TextColor(p.faint))
	btn.Tooltip(a.tr("Open a folder of Markdown files. You can copy it into the notebook or keep it where it is."))
	btn.Disabled(a.noteStoreRoot() == "")
	btn.OnClick(func() {
		nw.beginOpenLocalFolder()
	})
}

func (nw *Window) beginOpenLocalFolder() {
	a := nw.a
	root := a.noteStoreRoot()
	if root == "" {
		nw.say(a.tr("The notebook is not bound to a folder yet."))
		return
	}
	go func() {
		paths, err := pickNoteOpenFolder(mygo.OpenDialogOptions{
			Title:     a.tr("Open Local Folder"),
			Directory: true,
		})
		a.Update(func() {
			if err != nil || len(paths) == 0 {
				return
			}
			dir := filepath.Clean(paths[0])
			info, statErr := os.Stat(dir)
			if statErr != nil || !info.IsDir() {
				nw.say(a.trf("Could not open %s", dir))
				return
			}
			nw.openFolderPath = dir
			nw.openFolderName = filepath.Base(dir)
			nw.openFolderAsk = true
			a.redraw()
		})
	}()
}

func (nw *Window) openFolderDialog() {
	if !nw.openFolderAsk {
		return
	}
	a := nw.a
	name := nw.openFolderName
	overlay.Modal(a.tr("Open Local Folder"), &nw.openFolderAsk,
		overlay.ModalOptions{
			Close:  a.tr("Cancel"),
			Closed: a.bumpLater,
			Footer: func() {
				ui.Row().Style(style.Gap(6), style.Justify(style.End), style.Width(style.Fill)).Children(func() {
					textBtn(a.tr("Open Without Copying"), button.ButtonSoft).OnClick(func() {
						path := nw.openFolderPath
						nw.openFolderAsk, nw.openFolderPath, nw.openFolderName = false, "", ""
						nw.finishOpenLocalFolder(path, false)
					})
					textBtn(a.tr("Copy Into Library"), button.ButtonSolid).OnClick(func() {
						path := nw.openFolderPath
						nw.openFolderAsk, nw.openFolderPath, nw.openFolderName = false, "", ""
						nw.finishOpenLocalFolder(path, true)
					})
				})
			},
		}, func() {
			typography.Text(a.trf("Copy %q into the notebook library root, or open it in place without copying?", name),
				typography.TextOptions{}).Style(style.Width(style.Fill))
		})
}

func (nw *Window) finishOpenLocalFolder(dir string, copy bool) {
	a := nw.a
	docs, truncated, err := notes.ScanFolderDocs(dir)
	if err != nil {
		nw.say(err.Error())
		return
	}
	if len(docs) == 0 {
		nw.say(a.tr("No Markdown files found in that folder."))
		return
	}
	now := time.Now()
	var res notes.ImportFolderResult
	ok := a.notesWrite(func(l notes.Library) notes.Library {
		var next notes.Library
		var ierr error
		if copy {
			next, res, ierr = notes.CopyFolderInto(l, a.noteStoreRoot(), a.o.App, dir, docs, truncated, now)
		} else {
			next, res, ierr = notes.MountFolderInto(l, a.o.App, dir, docs, truncated, now)
		}
		if ierr != nil {
			err = ierr
			return l
		}
		return next
	})
	if err != nil {
		nw.say(err.Error())
		return
	}
	if !ok {
		nw.say(a.tr("Could not update the notebook library."))
		return
	}
	// After copy, pull asset sidecars beside the newly persisted notes.
	if copy && a.noteStore != nil {
		lib := a.noteLib
		for i, id := range res.NoteIDs {
			n, found := lib.NoteByID(id)
			if !found || n.External == "" || i >= len(docs) {
				continue
			}
			if err := notes.CopyNoteAssetsBeside(a.noteStoreRoot(), n.External, docs[i].AbsPath); err != nil {
				// 图没跟过来得有个去处地说一句。正文里的引用前缀已经在导入那一步换成了库里的
				// 新名字，夹子却没复制过来，人看到的就是满屏碎图标。界面上再说一句要新开一个
				// 英文词条，而 notebook 不自带词条表（options.go 里写着那本账在宿主那边结），
				// 所以这里只把它落到日志里：静默丢弃至少不能留下现场都没有。
				a.log(LogWarn, "imported note assets", "note", n.External, "source", docs[i].AbsPath, "error", err)
			}
		}
	}
	if len(res.NoteIDs) > 0 {
		a.notePoint(res.NoteIDs[0], res.FolderID)
	} else if res.FolderID != "" {
		v := a.loadView()
		if nw != nil {
			v = nw.view
		}
		v.Folder = res.FolderID
		v.Expanded = noteExpand(v.Expanded, res.FolderID, true)
		if nw != nil {
			nw.view = v
		}
		a.saveView(v)
	}
	msg := a.trf("Opened %d notes from %s", res.Count, dir)
	if truncated {
		msg = a.trf("Opened %d notes from %s (stopped at %d)", res.Count, dir, notes.MaxFolderImport)
	}
	nw.say(msg)
}
