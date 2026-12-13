package notebook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 剪贴板上有一张图：按下去要落进那一篇的附件夹，正文里插上裸相对路径，而且过闸门写
// 进库。三路缺一不可：只插文字不落图是碎图，只不落库是下次打开就没了。
func TestNoteInsertImageFromClipboard(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "带图的一篇", now)
	openNoteStore(t, a, lib)

	old := noteClipboardImage
	noteClipboardImage = func() []byte { return noteTestImage(t) }
	t.Cleanup(func() { noteClipboardImage = old })

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	// 插图如今只有「插入」那一列里那两条：同一个动作在一排里出现两次，人就分不清按哪一颗。
	if err := tt.Click("Insert"); err != nil {
		t.Fatalf("the insert trigger is not reachable: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Picture from the Clipboard"); err != nil {
		t.Fatalf("the clipboard image item is not reachable: %v", err)
	}
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if d == nil || d.state == nil {
		t.Fatal("the note has no draft to write the reference into")
	}
	text := d.state.Buffer.String()
	if !strings.Contains(text, "![](") || !strings.Contains(text, notes.AssetsSuffix+"/img-") {
		t.Fatalf("the buffer holds no asset reference: %q", text)
	}
	start := strings.Index(text, "](") + 2
	ref := text[start : start+strings.Index(text[start:], ")")]
	if _, err := os.Stat(filepath.Join(a.noteImageDir(one.ID), filepath.FromSlash(ref))); err != nil {
		t.Errorf("the picture is not on disk under %q: %v", ref, err)
	}
	// 正文落到了库与盘上：闸门不走完，重开窗口就看不见这一句。
	saved, ok := a.noteLib.NoteByID(one.ID)
	if !ok || !strings.Contains(saved.Body, notes.AssetsSuffix+"/img-") {
		t.Errorf("the saved note carries no reference: %+v", saved)
	}
	// 盘上那一条按索引说的位置读：正文按分区与目录链落子目录，硬编码 notes/ 顶层测的就
	// 不是库真实的形状了。
	raw, err := os.ReadFile(filepath.Join(a.noteStore.Root(), filepath.FromSlash(saved.External)))
	if err != nil {
		t.Fatalf("read the note file back: %v", err)
	}
	if !strings.Contains(string(raw), notes.AssetsSuffix+"/img-") {
		t.Errorf("the .md on disk has no reference: %q", raw)
	}
}

// 剪贴板上没图时要说一句：按下去什么也不发生与「你复制的不是图」是两个现场。
//
// 这里直接叫那一步而不是点按钮：toast 是在画帧的最开头被抽走的，而按钮的点击在同一
// 帧的后面一半才被认出来——多画一帧那句话就被自己咽掉了（上一段那个测试看的是落盘
// 的结果，不受这个时序影响）。
func TestNoteInsertImageSaysWhenClipboardIsEmpty(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "没图的", now)
	openNoteStore(t, a, lib)
	old := noteClipboardImage
	noteClipboardImage = func() []byte { return nil }
	t.Cleanup(func() { noteClipboardImage = old })

	nw := newNoteWindow(a, View{Selected: one.ID})
	nw.noteInsertClipboard()
	if nw.toast != "No image on the clipboard." {
		t.Errorf("the window said %q, want the one line about the clipboard", nw.toast)
	}
	// 一句都不能多：那句话只占窗口自己那一条 toast，不抢警告位（警告条说的是存不下）。
	if a.noteWarn != "" {
		t.Errorf("an empty clipboard raised the library warning: %q", a.noteWarn)
	}
}

// 从文件管理器里把一张图拖到正文上：落进这一篇的附件夹、正文插上裸相对路径、并且过闸门
// 写下去——与按那一个按钮同一条链路，只是文件是人拖来的。拖放与落点在哪些格子上：
// 两半正文都得收（只预览那一态也该能放图），而左边的树不该收——拖到树上是换个地方看，
// 不是往一篇笔记里添东西。后面那两句问的是话：一次拖进来一张图加一支文本，要说「收了
// 几张、跳过几支」；只拖进来不是图的那几支，要说那一句而不是端上系统报错。
func TestNoteDropImagesIntoTheNote(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "拖进来的一篇", now)
	openNoteStore(t, a, lib)

	dir := t.TempDir()
	pngPath := filepath.Join(dir, "接线图.png")
	if err := os.WriteFile(pngPath, noteTestImage(t), 0o644); err != nil {
		t.Fatal(err)
	}
	txtPath := filepath.Join(dir, "点表.txt")
	if err := os.WriteFile(txtPath, []byte("这不是图"), 0o644); err != nil {
		t.Fatal(err)
	}

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	info, ok := tt.AccessNamed("Note Text")
	if !ok {
		t.Fatal("the note body is not drawn to drop on")
	}
	if !tt.DropFiles(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}, pngPath) {
		t.Fatal("the note body took no dropped picture")
	}
	tt.Frame()

	d := a.noteDrafts[one.ID]
	text := d.state.Buffer.String()
	if !strings.Contains(text, notes.AssetsSuffix+"/img-") {
		t.Fatalf("the dropped picture left no reference: %q", text)
	}
	ref := text[strings.Index(text, "](")+2:]
	ref = ref[:strings.Index(ref, ")")]
	// 那句引用是相对**这一篇所在那一层**的（正文按分区与目录链落子目录），所以查盘也照
	// 那一层查：拿 notes/ 当基目录，图落在哪就说不准了。
	if _, err := os.Stat(filepath.Join(a.noteImageDir(one.ID), filepath.FromSlash(ref))); err != nil {
		t.Errorf("the dropped picture is not on disk under %q: %v", ref, err)
	}
	saved, ok := a.noteLib.NoteByID(one.ID)
	if !ok || !strings.Contains(saved.Body, notes.AssetsSuffix+"/img-") {
		t.Errorf("the dropped reference never reached the library: %+v", saved)
	}
	// 左边那一棵不收：拖到树上是换个地方看，不是往一篇笔记里添东西。一收就变成“我刚才是
	// 不是把图丢到了整本库里”，而那一句谁答不上来。
	row, ok := tt.AccessNamed("拖进来的一篇")
	if !ok {
		t.Fatal("that note is not listed in the tree to drop beside")
	}
	if tt.DropFiles(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}, pngPath) {
		t.Error("the folder tree took a dropped picture")
	}

	// 那一句「跳过几支」直接叫那一步问：这一扇窗口在重装配时把话交给 c.Toast，要到
	// 下一帧才画出来，所以断言屏幕上看见的那一句，而不是那个中转字段——重装配已经把它
	// 抽走了，留下来反而是「没人问的一句话」。
	nw.noteInsertDropped([]string{pngPath, txtPath})
	tt.Frame()
	if want := fmt.Sprintf("%d pictures were added, and %d files were skipped.", 1, 1); !tt.HasExactText(want) {
		t.Errorf("a mixed drop did not say how many it took and skipped: %q", tt.Texts())
	}
	nw.noteInsertDropped([]string{txtPath})
	tt.Frame()
	if want := "Those files are not pictures this notebook can keep."; !tt.HasExactText(want) {
		t.Errorf("a drop of nothing but non-pictures did not say so: %q", tt.Texts())
	}
	if got := d.state.Buffer.String(); strings.Count(got, notes.AssetsSuffix+"/img-") != 2 {
		t.Errorf("the rejected drop still wrote into the body: %q", got)
	}
}

// Ctrl+V（经 OnInput 的粘贴事件）在剪贴板只有图时落进 文件名_assets/：菜单那条路已经测过，
// 这里钉的是快捷键那一条——编辑器默认 Paste 只读文字，不拦就会贴空串。
func TestNotePasteImageWithCtrlV(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "粘贴图", now)
	openNoteStore(t, a, lib)

	oldImg, oldText := noteClipboardImage, noteClipboardText
	noteClipboardImage = func() []byte { return noteTestImage(t) }
	noteClipboardText = func() string { return "" }
	t.Cleanup(func() {
		noteClipboardImage = oldImg
		noteClipboardText = oldText
	})

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame() // 装草稿与编辑器状态
	if !nw.notePasteImage(editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyV, Mods: ui.Ctrl}) {
		t.Fatal("paste with an image on the clipboard was not taken")
	}
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if d == nil || d.state == nil {
		t.Fatal("the note has no draft")
	}
	text := d.state.Buffer.String()
	if !strings.Contains(text, notes.AssetsSuffix+"/img-") {
		t.Fatalf("Ctrl+V did not insert an assets reference: %q", text)
	}
	start := strings.Index(text, "](") + 2
	ref := text[start : start+strings.Index(text[start:], ")")]
	if _, err := os.Stat(filepath.Join(a.noteImageDir(one.ID), filepath.FromSlash(ref))); err != nil {
		t.Errorf("pasted picture missing on disk under %q: %v", ref, err)
	}
}
