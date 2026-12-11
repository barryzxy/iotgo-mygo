package notebook

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 阅读态里的一句 [[目标篇|那一篇]] 要能点跳到那一篇，而且不能把渲染用的改写漏回编辑那
// 一半：buffer 里必须还是人写的 [[..]]，否则他下一次保存就被换成 iotgo-note:<id> 了。
func TestNoteWikiLinkJumpsInPreview(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, src := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, src.ID, "起链的一篇", now)
	lib, dst := notes.NewNote(lib, "", now)
	lib = notes.SetTitle(lib, dst.ID, "目标篇", now)
	lib = noteTestBody(lib, src.ID, "看 [[目标篇|那一篇]]。\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: src.ID, Mode: noteModePreview})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	if !clickLink(tt, "那一篇") {
		t.Fatalf("the alias of the wiki link is not a clickable link; screen text: %q", tt.Texts())
	}
	tt.Frame()
	if nw.view.Selected != dst.ID {
		t.Fatalf("after the click view.Selected = %q, want the target %q", nw.view.Selected, dst.ID)
	}
	if d := a.noteDrafts[src.ID]; d == nil || !strings.Contains(d.state.Buffer.String(), "[[目标篇|那一篇]]") {
		t.Errorf("the rendered text leaked into the editor buffer: %+v", d)
	}
}

// 一条指不到任何一篇的 [[没写过的篇]]：点它要说「没有」并把「就这个名字新建一篇」摆在
// 眼前。只报错不给动作是半成品——写下那一的人心里清楚要的是哪一篇。
func TestNoteMissingWikiLinkOffersToCreate(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, src := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, src.ID, "写着断链的一篇", now)
	lib = noteTestBody(lib, src.ID, "还得写一篇 [[没写过的篇]]。\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: src.ID, Mode: noteModePreview})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	if !clickLink(tt, "没写过的篇") {
		t.Fatalf("a broken wiki link is not clickable at all; screen text: %q", tt.Texts())
	}
	tt.Frame()
	if nw.missing != "没写过的篇" {
		t.Fatalf("missing = %q, want the title of that broken link", nw.missing)
	}
	if err := tt.Click("Create it"); err != nil {
		t.Fatalf("the window offers no way to create it: %v", err)
	}
	tt.Frame()

	if len(a.noteLib.Notes) != 2 {
		t.Fatalf("the library has %d notes after creating one, want 2", len(a.noteLib.Notes))
	}
	if nw.view.Selected == src.ID {
		t.Fatalf("the new note is not selected (still on %q)", nw.view.Selected)
	}
	d := a.noteDrafts[nw.view.Selected]
	if d == nil || d.title != "没写过的篇" {
		t.Errorf("the new note carries no title: %+v", d)
	}
	if nw.missing != "" {
		t.Errorf("the question is still on screen after it was answered: %q", nw.missing)
	}
}
