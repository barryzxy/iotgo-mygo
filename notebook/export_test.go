package notebook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 「导出」那一列得真能开、那一行得真能跑。菜单换成库的 AnchorMenu 之后，开合是窗口上
// 跨帧的那一个 bool，选中哪一行只在画完它的那一帧读得到，所以这一趟走的是人的手势：
// 点触发、上一帧、点那一行。
func TestNoteExportMenuRunsTheRowPicked(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "导出的一篇", now)
	lib = noteTestBody(lib, one.ID, "带过去的一句话\n")
	openNoteStore(t, a, lib)

	path := filepath.Join(t.TempDir(), "all.zip")
	old := pickNoteExportFile
	pickNoteExportFile = func(mygo.SaveDialogOptions) (string, error) { return path, nil }
	t.Cleanup(func() { pickNoteExportFile = old })

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 1200, 800)
	tt.Frame()
	if err := tt.Click("Export"); err != nil {
		t.Fatalf("the export trigger is not reachable: %v", err)
	}
	tt.Frame()
	// The whole notebook is the second row and both are live here: one note is
	// selected and the library is not empty.
	if err := tt.Click("Export the Whole Notebook"); err != nil {
		t.Fatalf("the trigger opened no list: %v", err)
	}
	tt.Frame()

	// The zip row asks for a name ending in .zip; the seam answers with one path
	// whatever it is asked, so what arrived is a zip of the library, not the note.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("picking the row wrote nothing: %v", err)
	}
	if len(data) < 22 || !strings.HasPrefix(string(data), "PK") {
		t.Fatalf("the file holds %d bytes and does not read as an archive", len(data))
	}
}
