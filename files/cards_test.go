package files

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFileCard(t *testing.T) {
	item := FileItem{Name: "note.txt", Size: 12, Modified: time.Now()}
	changed := 0
	action := FileActionNone
	tt := ui.NewTester(padded(func() {
		root, _ := FileCard(item, &action, FileCardOptions{})
		root.OnChange(func() { changed++ })
	}), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "File actions")
	if err := tt.ChooseMenuItem("Rename"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if changed != 1 || action != FileActionRename {
		t.Errorf("changed %d action %v", changed, action)
	}
	cues(t, before, sound.Tap)
}

func TestFolderCard(t *testing.T) {
	opened := false
	tt := ui.NewTester(padded(func() {
		FolderCard("Documents", 8, &opened, FolderCardOptions{})
	}), 500, 200)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Documents")
	if !opened {
		t.Error("folder did not open")
	}
	cues(t, before, sound.Open)
	one := false
	single := ui.NewTester(padded(func() {
		FolderCard("One", 1, &one, FolderCardOptions{})
	}), 500, 200)
	if !single.HasText("1 item") || single.HasText("1 items") {
		t.Errorf("singular count %q", single.Texts())
	}
}

func TestPathBar(t *testing.T) {
	at := 2
	tt := ui.NewTester(padded(func() { PathBar("Path", []string{"home", "work", "docs"}, &at) }), 500, 200)
	settles(t, tt)
	before := baseline()
	click(t, tt, "work")
	if at != 1 {
		t.Errorf("at %d", at)
	}
	cues(t, before, sound.Tap)
}

func TestNewFolder(t *testing.T) {
	name := ""
	tt := ui.NewTester(padded(func() {
		NewFolder(&name, NewFolderOptions{})
	}), 500, 200)
	settles(t, tt)
	click(t, tt, "Folder name")
	tt.Type("Assets")
	before := baseline()
	click(t, tt, "Create")
	if name != "Assets" {
		t.Errorf("name %q", name)
	}
	cues(t, before, sound.Pop)
}

func TestNewFolderEnter(t *testing.T) {
	name := ""
	submitted := 0
	tt := ui.NewTester(padded(func() {
		_, create := NewFolder(&name, NewFolderOptions{})
		create.OnChange(func() { submitted++ })
	}), 500, 200)
	settles(t, tt)
	click(t, tt, "Folder name")
	tt.Type("Assets")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 {
		t.Errorf("Enter submissions %d", submitted)
	}
}

func TestRenameRow(t *testing.T) {
	name := "old.txt"
	tt := ui.NewTester(padded(func() { RenameRow(&name) }), 500, 200)
	settles(t, tt)
	r, ok := tt.Find("old.txt")
	if !ok {
		t.Fatal("old name missing")
	}
	before := baseline()
	// 双击进入编辑：1.0 的 EditableText 认的是 ev.Clicks == 2，两次独立的
	// ClickAt 各自带着 1 次点击，合不成双击。
	tt.ClickCount(ui.Point{X: r.X + 5, Y: r.Y + 5}, 2)
	tt.Type("new")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if name != "new.txt" {
		t.Errorf("name %q", name)
	}
	cues(t, before, sound.Success)
}

func TestRenameRowRejectsEmpty(t *testing.T) {
	name := "old.txt"
	tt := ui.NewTester(padded(func() { RenameRow(&name) }), 500, 200)
	settles(t, tt)
	r, ok := tt.Find("old.txt")
	if !ok {
		t.Fatal("old name missing")
	}
	tt.ClickCount(ui.Point{X: r.X + 5, Y: r.Y + 5}, 2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if name != "old.txt" {
		t.Errorf("empty rename kept %q", name)
	}
}

func TestRenameRowExternalUpdate(t *testing.T) {
	// 外部改名在 1.0 只能经信号推：视图体只跑一轮，写给宿主字符串没人看得见，
	// 所以这里把它包进 DynamicOn，换名字就重建那一行（真实调用点也是这么接的）。
	name := ui.NewSignal("old.txt")
	cur := "old.txt"
	tt := ui.NewTester(padded(func() {
		ui.DynamicOn(name.Get, func(v string) {
			cur = v
			RenameRow(&cur)
		})
	}), 500, 200)
	settles(t, tt)
	name.Set("new.txt")
	tt.Frame()
	r, ok := tt.Find("new.txt")
	if !ok {
		t.Fatal("new name missing")
	}
	tt.ClickCount(ui.Point{X: r.X + 5, Y: r.Y + 5}, 2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.HasText("new.txt") {
		t.Errorf("rollback restored %q", tt.Texts())
	}
}

func TestMoveDialog(t *testing.T) {
	target := -1
	tt := ui.NewTester(padded(func() {
		MoveDialog("Move file", []string{"home", "work/docs"}, &target, MoveDialogOptions{})
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "work/docs")
	click(t, tt, "Move")
	if target != 1 {
		t.Errorf("target %d", target)
	}
	cues(t, before, sound.Select, sound.Drop)
}
