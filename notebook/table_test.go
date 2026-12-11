package notebook

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 表格里的那一下 Tab 跳格子而不是缩进：要整格选中（选中了直接打字就是重写那一格），
// 而 Shift+Tab 回一格时得真的回到上一格——光标放在格尾的话每一格都算「已经走进去了」，
// 回跳会在原地反复选同一格，这一条测的就是那个坑。
func TestNoteTableTabWalksCells(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "点表一篇", now)
	lib = noteTestBody(lib, one.ID, "| 名字 | 地址 |\n| --- | --- |\n| 温度 | 40001 |\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	body := d.state.Buffer.String()
	name := strings.Index(body, "名字")
	if name < 0 {
		t.Fatalf("the test table is not in the draft: %q", body)
	}
	d.state.Select(name, name)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := d.state.SelectedText(); got != "地址" {
		t.Fatalf("Tab inside a table selected %q, want the next cell", got)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if got := d.state.SelectedText(); got != "名字" {
		t.Fatalf("Shift+Tab went to %q, want the cell before it", got)
	}
	// 选中着打字就是换掉那一格：这才叫就地改，而不是先自己把旧值删干净。
	tt.Type("从站")
	tt.Frame()
	if got := d.state.Buffer.String(); !strings.Contains(got, "| 从站 |") || strings.Contains(got, "名字") {
		t.Errorf("typing over the selected cell left %q", got)
	}
}

// 最后一格上再按 Tab 补一行空格子并把光标放进去：填表时最不该动的就是「先出表、回车、
// 再回表」那三下。补的这一行必须一次撤销就能收回（它是一笔 Edit，不是几次按键）。
func TestNoteTableTabAddsARowAtTheEnd(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "末尾加行", now)
	lib = noteTestBody(lib, one.ID, "| 名字 | 地址 |\n| --- | --- |\n| 温度 | 40001 |\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	orig := d.state.Buffer.String()
	last := strings.Index(orig, "40001")
	d.state.Select(last, last)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	grew := d.state.Buffer.String()
	if strings.Count(grew, "\n") != strings.Count(orig, "\n")+1 {
		t.Fatalf("Tab on the last cell added no row: %q", grew)
	}
	if !strings.Contains(grew, "40001") {
		t.Errorf("the row already there did not survive the grow: %q", grew)
	}
	d.state.Run(editor.Undo)
	if got := d.state.Buffer.String(); got != orig {
		t.Errorf("one undo did not put the table back: %q", got)
	}
}
