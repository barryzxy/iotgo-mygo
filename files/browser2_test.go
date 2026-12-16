package files

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDownloadRowTimeLeft(t *testing.T) {
	opened := false
	item := FileItem{Name: "dataset.zip", Size: 10_000_000}
	tt := ui.NewTester(padded(func() { DownloadRow(item, 0.5, 1_000_000, &opened, DownloadRowOptions{}) }), 500, 200)
	settles(t, tt)
	if !tt.HasText("5s left") || tt.HasText("Open") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestColumnBrowserHidesUnchosenDepths(t *testing.T) {
	columns := [][]string{{"Finance", "Marketing"}, {"Reports", "Receipts"}, {"Q3.pdf"}}
	selected := []int{0, -1, -1}
	tt := ui.NewTester(padded(func() { ColumnBrowser("Browse", columns, &selected) }), 600, 300)
	settles(t, tt)
	if !tt.HasText("Reports") || tt.HasText("Q3.pdf") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Reports")
	settles(t, tt)
	if selected[1] != 0 || !tt.HasText("Q3.pdf") {
		t.Errorf("selected %v texts %q", selected, tt.Texts())
	}
	click(t, tt, "Marketing")
	settles(t, tt)
	if selected[1] != -1 || tt.HasText("Q3.pdf") {
		t.Errorf("deeper columns stayed: %v %q", selected, tt.Texts())
	}
}

func TestConflictShowsBothCopies(t *testing.T) {
	at := time.Date(2026, 10, 24, 9, 0, 0, 0, time.UTC)
	mine := FileItem{Name: "budget.xlsx", Size: 120_000, Modified: at}
	theirs := FileItem{Name: "budget.xlsx", Size: 98_000, Modified: at.Add(-time.Hour)}
	choice := ConflictNone
	tt := ui.NewTester(padded(func() {
		Conflict("budget.xlsx changed twice", mine, theirs, &choice, ConflictOptions{})
	}), 500, 300)
	settles(t, tt)
	if !tt.HasText("Your copy") || !tt.HasText("Their copy") || !tt.HasText("Oct 24, 08:00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestFileTagsAndThumbsMove(t *testing.T) {
	flags := []bool{false, false}
	tags := ui.NewTester(padded(func() { FileTags("Tags", []string{"Invoices", "Urgent"}, &flags) }), 500, 150)
	settles(t, tags)
	click(t, tags, "Urgent")
	// 勾上之后的弹跳是补间：1.0 的 Tester 不报待跑帧，只能看画面还在不在变。
	if !moves(tags, 100*time.Millisecond) {
		t.Error("the tag check does not pop")
	}
	// 宿主从别处批量打标（一键全选、从存档恢复）：直接把切片那一格改真，对勾也得跟上来。
	// 先拿刚点过的 Urgent 对照一下，证明 Checked 找对了人：每枚标签都带同名 Tooltip，
	// Tester.find 自最上层往下走，指针停在按钮上时命中的是那条提示文字。
	tags.MoveTo(ui.Point{X: 2, Y: 2})
	tags.Advance(time.Second)
	tags.Frame()
	popped := tags.Checked("Urgent")
	flags[0] = true
	tags.Advance(3 * time.Second)
	tags.Frame()
	if !popped || !tags.Checked("Invoices") {
		t.Errorf("宿主写 flags[0]=true 后 Invoices=%v，点过的 Urgent=%v（写前 %v）", tags.Checked("Invoices"), tags.Checked("Urgent"), popped)
	}
	zoom, chosen := 1.0, -1
	thumbs := ui.NewTester(padded(func() { Thumbs("Thumbs", sampleFiles(), &zoom, &chosen, ThumbsOptions{}) }), 500, 400)
	settles(t, thumbs)
	before := find(t, thumbs, "a.go")
	// 拖滑块推的是信号本身；宿主从别处写 *zoom 得靠桥的轮询那一头才进得来。
	track := find(t, thumbs, "Zoom")
	at := ui.Point{X: track.X + track.W*0.9, Y: track.Y + track.H/2}
	thumbs.Press(at, 0)
	thumbs.Release(at)
	if !moves(thumbs, 100*time.Millisecond) {
		t.Error("tiles jump to the new zoom")
	}
	settles(t, thumbs)
	if after := find(t, thumbs, "a.go"); after.W <= before.W {
		t.Errorf("tile did not grow: %v -> %v", before.W, after.W)
	}
	// 缩放同理：宿主把 zoom 从别处拨到 1 与 2（存档恢复、按档位的热键），瓦片宽度得成
	// 比例，而不是停在装配那一轮按当时的值算好了就不再动。
	zoom = 1
	settles(t, thumbs)
	thumbs.Frame()
	one := find(t, thumbs, "a.go").W
	zoom = 2
	settles(t, thumbs)
	thumbs.Frame()
	if two := find(t, thumbs, "a.go").W; two < one*2-2 || two > one*2+2 {
		t.Errorf("宿主写 zoom=2 后瓦片宽 %v, 应是 zoom=1 时 %v 的两倍", two, one)
	}
}
