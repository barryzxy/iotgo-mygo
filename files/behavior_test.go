package files

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFileListPutsFoldersFirstAndSlidesOnSort(t *testing.T) {
	now := time.Now()
	list := []FileItem{
		{Name: "budget.xlsx", Size: 9000, Modified: now},
		{Name: "Archive", Dir: true, Modified: now},
		{Name: "agenda.md", Size: 120, Modified: now.Add(-time.Hour)},
	}
	selected, sort := -1, SortName
	tt := ui.NewTester(padded(func() { FileList("Files", list, &selected, &sort, FileListOptions{}) }), 600, 300)
	settles(t, tt)
	texts := tt.Texts()
	if a, b := slices.Index(texts, "Archive"), slices.Index(texts, "agenda.md"); a < 0 || b < 0 || a > b {
		t.Fatalf("folders do not lead: %q", texts)
	}
	click(t, tt, "Size")
	if !moves(tt, 50*time.Millisecond) {
		t.Error("rows jump to their new order")
	}
	settles(t, tt)
	if a, b := find(t, tt, "agenda.md"), find(t, tt, "budget.xlsx"); a.Y > b.Y {
		t.Errorf("size order: agenda at %v, budget at %v", a.Y, b.Y)
	}
	panics(t, func() {
		ui.Render(func() {
			FileList("x", []FileItem{{Name: "a"}, {Name: "a"}}, &selected, &sort, FileListOptions{})
		}, 100, 100, 1)
	})
}

func TestNewFolderRefusesSlashes(t *testing.T) {
	name := ""
	submitted := 0
	tt := ui.NewTester(padded(func() {
		_, create := NewFolder(&name, NewFolderOptions{})
		create.OnChange(func() { submitted++ })
	}), 500, 200)
	settles(t, tt)
	click(t, tt, "Folder name")
	tt.Type("Q3/plans")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 0 || !tt.HasText(`Names cannot contain / or \`) {
		t.Errorf("submitted %d texts %q", submitted, tt.Texts())
	}
}

func TestRenameRowGlowsOnSave(t *testing.T) {
	name := "draft.md"
	tt := ui.NewTester(padded(func() { RenameRow(&name) }), 500, 200)
	settles(t, tt)
	r := find(t, tt, "draft.md")
	px := func() [4]uint8 {
		p := tt.Image().RGBAAt(int(r.X+r.W)+40, int(r.Y+r.H/2))
		return [4]uint8{p.R, p.G, p.B, p.A}
	}
	rest := px()
	before := baseline()
	// 双击进入编辑：1.0 的 EditableText 认 ev.Clicks == 2，两次独立 ClickAt 合不成双击。
	tt.ClickCount(ui.Point{X: r.X + 5, Y: r.Y + 5}, 2)
	tt.Type("final")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if name != "final.md" || px() == rest {
		t.Errorf("name %q, no glow after the rename", name)
	}
	cues(t, before, sound.Success)
	settles(t, tt)
	if px() != rest {
		t.Error("the glow stays")
	}
}

func TestDropzoneCountsFiles(t *testing.T) {
	paths := []string{"/Users/ana/q3.pdf"}
	tt := ui.NewTester(padded(func() { Dropzone("Upload", &paths, DropzoneOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("1 file added") {
		t.Errorf("texts %q", tt.Texts())
	}
	// 第二个文件走真实拖放：1.0 里宿主 append 自己的切片推不动画面，计数长在
	// OnFileDrop 的接收端上，只有丢进去才会变。
	r := find(t, tt, "Upload")
	if !tt.DropFiles(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, "/Users/ana/q4.pdf") {
		t.Fatal("the dropzone took no drop")
	}
	settles(t, tt)
	if !tt.HasText("2 files added") {
		t.Errorf("texts %q", tt.Texts())
	}
	if len(paths) != 2 || paths[1] != "/Users/ana/q4.pdf" {
		t.Errorf("paths %q", paths)
	}
}

func TestMoveDialogNamesTarget(t *testing.T) {
	target := -1
	tt := ui.NewTester(padded(func() {
		MoveDialog("Move file", []string{"Projects", "Projects/Billing"}, &target, MoveDialogOptions{})
	}), 500, 300)
	settles(t, tt)
	click(t, tt, "Projects/Billing")
	settles(t, tt)
	if !tt.HasText("Move to Projects/Billing") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, func() {
		ui.Render(func() {
			MoveDialog("x", []string{"a", "a"}, &target, MoveDialogOptions{})
		}, 100, 100, 1)
	})
}

func TestPathBarKeepsIdentityAcrossPaths(t *testing.T) {
	// 换整条路径在 1.0 只能经信号重挂一次：视图体不回来，宿主换切片本身没人看得见。
	// 按住的旧段随重挂卸载，松手落在新路径的第 1 段上也不该认领。
	parts := ui.NewSignalFunc([]string{"Home", "Projects", "Billing"}, func(a, b []string) bool { return slices.Equal(a, b) })
	at := 2
	tt := ui.NewTester(padded(func() {
		ui.Dynamic(func() { PathBar("Path", parts.Get(), &at) })
	}), 500, 200)
	settles(t, tt)
	r := find(t, tt, "Projects")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	parts.Set([]string{"Home", "Photos", "2026"})
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
	if at != 2 {
		t.Errorf("a new folder under the pointer fired: at %d", at)
	}
}

// find is the rect of s, else a fatal error.
func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}
