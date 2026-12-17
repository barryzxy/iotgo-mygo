package files

import (
	"image"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestStorage(t *testing.T) {
	parts := []StoragePart{{Name: "Images", Bytes: 40}, {Name: "Code", Bytes: 10}}
	tt := ui.NewTester(padded(func() { Storage("Storage", parts, 100, StorageOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("50 B") || !tt.HasText("of") || !tt.HasText("Images") || !tt.HasText("Free") || !tt.HasText("50%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSyncRow(t *testing.T) {
	item := sampleFiles()[0]
	tt := ui.NewTester(padded(func() { SyncRow(item, Syncing, SyncRowOptions{}) }), 500, 150)
	tt.Frame()
	// 转圈是常驻动画：1.0 的 Tester 不再报待跑帧，只能看画面还在不在动。
	if !tt.HasText("Syncing") || !moves(tt, 100*time.Millisecond) {
		t.Errorf("mark does not spin, texts %q", tt.Texts())
	}
	done := ui.NewTester(padded(func() { SyncRow(item, Synced, SyncRowOptions{}) }), 500, 150)
	settles(t, done)
}

func TestDownloadRow(t *testing.T) {
	opened := false
	tt := ui.NewTester(padded(func() {
		DownloadRow(sampleFiles()[0], 1, 20, &opened, DownloadRowOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Open")
	if !opened {
		t.Error("download did not open")
	}
	cues(t, before, sound.Success)
}

func TestZipList(t *testing.T) {
	opened := -1
	entries := []ZipEntry{{Name: "a.txt", Size: 100, Compressed: 40}}
	tt := ui.NewTester(padded(func() {
		ZipList("Archive", entries, &opened, ZipListOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "a.txt")
	settles(t, tt)
	if opened != 0 || !tt.HasText("Compressed") || !tt.HasText("−60%") {
		t.Errorf("opened %d texts %q", opened, tt.Texts())
	}
	cues(t, before, sound.Toggle)
}

func TestImageFiles(t *testing.T) {
	selected := -1
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	images := []ImageFile{{Item: sampleFiles()[0], Image: bitmap}, {Item: sampleFiles()[1], Image: bitmap}}
	tt := ui.NewTester(padded(func() { ImageFiles("Images", images, &selected) }), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "a.go")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Select)
}

func TestCompress(t *testing.T) {
	tt := ui.NewTester(padded(func() { Compress("Compress", 100, 50, CompressOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("50 B smaller") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCompressGrowth(t *testing.T) {
	growth := ui.NewTester(padded(func() { Compress("Grow", 1, 9, CompressOptions{}) }), 500, 180)
	settles(t, growth)
	empty := ui.NewTester(padded(func() { Compress("Empty", 0, 0, CompressOptions{}) }), 500, 180)
	settles(t, empty)
}

func TestCompressCopy(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Compress("Grow", 1, 9, CompressOptions{Larger: "%s more"})
	}), 500, 180)
	if !tt.HasText("8 B more") {
		t.Errorf("custom copy %q", tt.Texts())
	}
}

func TestFileSearch(t *testing.T) {
	query, kind := "", ""
	selected := -1
	tt := ui.NewTester(padded(func() {
		FileSearch("Search", sampleFiles(), &query, &kind, &selected, FileSearchOptions{})
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, ".go")
	if kind != ".go" || tt.HasText("z.txt") {
		t.Errorf("kind %q texts %q", kind, tt.Texts())
	}
	click(t, tt, "a.go")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Select, sound.Select)
	// 宿主从别处填查询词（粘贴、快捷键、从历史恢复）：命中列表得跟着过滤。桥只有
	// 写回那一头时 hits memo 听不见这次改动，a.go 仍挂在结果里。
	kind = ""
	query = "z"
	settles(t, tt)
	tt.Frame()
	if !tt.HasText("z.txt") || tt.HasText("a.go") {
		t.Errorf("宿主写 query=%q 后: %q", query, tt.Texts())
	}
}

func TestFileSearchNoopFilter(t *testing.T) {
	query, kind := "", ""
	selected, changed := -1, 0
	tt := ui.NewTester(padded(func() {
		FileSearch("Search", sampleFiles(), &query, &kind, &selected, FileSearchOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "All")
	if changed != 0 {
		t.Errorf("active All reported %d changes", changed)
	}
	cues(t, before)
}

func TestColumnBrowser(t *testing.T) {
	selected := []int{0, 0}
	columns := [][]string{{"home", "docs"}, {"old"}}
	tt := ui.NewTester(padded(func() { ColumnBrowser("Browse", columns, &selected) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "docs")
	if selected[0] != 1 || selected[1] != -1 {
		t.Errorf("selected %v", selected)
	}
	cues(t, before, sound.Select)
}

func TestFileCrumbs(t *testing.T) {
	at := 0
	tt := ui.NewTester(padded(func() {
		FileCrumbs("Path", []string{"home", "docs"}, &at, FileCrumbsOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "docs")
	if err := tt.ChooseMenuItem("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if at != 1 {
		t.Errorf("at %d", at)
	}
	cues(t, before, sound.Open)
}

func TestQuotaWarning(t *testing.T) {
	upgraded := false
	tt := ui.NewTester(padded(func() {
		QuotaWarning(90, 100, &upgraded, QuotaWarningOptions{})
	}), 500, 200)
	settles(t, tt)
	click(t, tt, "Upgrade")
	if !upgraded {
		t.Error("quota was not upgraded")
	}
	settles(t, tt)
	if !tt.HasText("Plan upgraded") || tt.HasText("Upgrade") {
		t.Errorf("texts %q", tt.Texts())
	}
	if recent := sound.Recent(); recent[len(recent)-1] != sound.Warning {
		t.Errorf("cues %v", recent)
	}
}

func TestStarred(t *testing.T) {
	starred := []bool{false, false}
	tt := ui.NewTester(padded(func() {
		Starred("Starred", sampleFiles(), &starred, StarredOptions{})
	}), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Star a.go")
	if !starred[1] {
		t.Errorf("starred %v", starred)
	}
	cues(t, before, sound.Toggle)
}

func TestConflict(t *testing.T) {
	choice := ConflictNone
	mine, theirs := sampleFiles()[0], sampleFiles()[1]
	tt := ui.NewTester(padded(func() { Conflict("Conflict", mine, theirs, &choice, ConflictOptions{}) }), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Keep both")
	if choice != KeepBoth {
		t.Errorf("choice %v", choice)
	}
	cues(t, before, sound.Select)
}

// 点另一种处理办法后，按钮排的选中态跟着挪过去；把 sel.Set 摘回 root.SetChanged()，这条正好红。
func TestConflictFollowsClick(t *testing.T) {
	choice := KeepMine
	mine, theirs := sampleFiles()[0], sampleFiles()[1]
	tt := ui.NewTester(padded(func() { Conflict("Conflict", mine, theirs, &choice, ConflictOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.Checked("Keep mine") {
		t.Fatalf("装配轮没把当前办法标成选中")
	}
	click(t, tt, "Keep theirs")
	settles(t, tt)
	if choice != KeepTheirs || !tt.Checked("Keep theirs") || tt.Checked("Keep mine") {
		t.Errorf("点了 Keep theirs 之后: choice=%v theirs=%v mine=%v", choice, tt.Checked("Keep theirs"), tt.Checked("Keep mine"))
	}
}

func TestSelectBar(t *testing.T) {
	action := SelectNone
	tt := ui.NewTester(padded(func() { SelectBar(3, &action, SelectBarOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Delete")
	if action != SelectDelete {
		t.Errorf("action %v", action)
	}
	cues(t, before, sound.Tap)
}

func TestFileTags(t *testing.T) {
	selected := []bool{false, false}
	tt := ui.NewTester(padded(func() {
		FileTags("Tags", []string{"work", "urgent"}, &selected)
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "urgent")
	if !selected[1] {
		t.Errorf("selected %v", selected)
	}
	cues(t, before, sound.Toggle)
}

func TestUploadButtonRow(t *testing.T) {
	action := UploadNone
	tt := ui.NewTester(padded(func() {
		UploadButtonRow(&action, UploadButtonRowOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Upload")
	if action != UploadFiles {
		t.Errorf("action %v", action)
	}
	click(t, tt, "New")
	if err := tt.ChooseMenuItem("New folder"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if action != UploadNewFolder {
		t.Errorf("menu action %v", action)
	}
	cues(t, before, sound.Open, sound.Open)
}

func TestFileTypeFilter(t *testing.T) {
	selected := -1
	types := []TypeCount{{Kind: "Text", Sample: "a.txt", Count: 2}, {Kind: "Go", Sample: "a.go", Count: 1}}
	tt := ui.NewTester(padded(func() {
		FileTypeFilter("Types", types, &selected)
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Go 1")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Toggle)
}

// 点一颗 chip 亮起、再点同一颗取消；把 sel.Set 摘回 root.SetChanged()，第二下就取消不掉，这条正好红。
func TestFileTypeFilterTogglesOff(t *testing.T) {
	selected := -1
	types := []TypeCount{{Kind: "Text", Sample: "a.txt", Count: 2}, {Kind: "Go", Sample: "a.go", Count: 1}}
	tt := ui.NewTester(padded(func() { FileTypeFilter("Types", types, &selected) }), 500, 180)
	settles(t, tt)
	click(t, tt, "Go 1")
	settles(t, tt)
	if selected != 1 || !tt.Checked("Go 1") {
		t.Fatalf("点了 Go 之后: selected=%d checked=%v", selected, tt.Checked("Go 1"))
	}
	click(t, tt, "Go 1")
	settles(t, tt)
	if selected != -1 || tt.Checked("Go 1") {
		t.Errorf("再点 Go 之后: selected=%d checked=%v", selected, tt.Checked("Go 1"))
	}
}

func TestThumbsCopy(t *testing.T) {
	zoom, selected := 1.0, -1
	tt := ui.NewTester(padded(func() {
		Thumbs("Thumbs", sampleFiles(), &zoom, &selected, ThumbsOptions{Zoom: "Magnification"})
	}), 500, 350)
	if !tt.HasText("Magnification") {
		t.Errorf("custom zoom %q", tt.Texts())
	}
}

func TestThumbs(t *testing.T) {
	zoom, selected := 1.0, -1
	tt := ui.NewTester(padded(func() {
		Thumbs("Thumbs", sampleFiles(), &zoom, &selected, ThumbsOptions{})
	}), 500, 350)
	settles(t, tt)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if zoom <= 1 {
		t.Errorf("zoom %v", zoom)
	}
	click(t, tt, "a.go")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Tick, sound.Select)
	// 宿主从别处换选中（键盘走位、从存档恢复）：亮的那格得跟着换。桥只挂
	// ui.Watch 那一头的写回时，信号听不见，Checked 停在装配那一刻。
	selected = 0
	settles(t, tt)
	tt.Frame()
	if !tt.Checked("z.txt") || tt.Checked("a.go") {
		t.Errorf("宿主写 selected=0 后: z.txt=%v a.go=%v", tt.Checked("z.txt"), tt.Checked("a.go"))
	}
}
