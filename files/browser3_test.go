package files

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestColumnBrowserScrollsLongColumns(t *testing.T) {
	var names []string
	for i := range 20 {
		names = append(names, fmt.Sprintf("invoice-%02d.pdf", i+1))
	}
	selected := []int{-1}
	tt := ui.NewTester(padded(func() { ColumnBrowser("Browse", [][]string{names}, &selected) }), 500, 400)
	settles(t, tt)
	first := find(t, tt, names[0])
	tt.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}, 0, 2000)
	settles(t, tt)
	if r := find(t, tt, names[19]); r.H == 0 {
		t.Fatal("the last row has no height after scrolling")
	}
	click(t, tt, names[19])
	if selected[0] != 19 {
		t.Errorf("selected %v", selected)
	}
}

func TestColumnBrowserKeysWholePaths(t *testing.T) {
	// 宿主换祖先在 1.0 只能经信号重挂一次：视图体不回来，写切片没人看得见。
	// 重挂后旧行卸载，松手时同一坐标下已经是新祖先的列，不该被认成刚才按下的那一行。
	columns := [][]string{{"Finance", "Marketing"}, {"Reports"}, {"budget.xlsx"}}
	picked := ui.NewSignalFunc([]int{0, 0, -1}, func(a, b []int) bool { return slices.Equal(a, b) })
	selected := picked.Peek()
	tt := ui.NewTester(padded(func() {
		ui.Dynamic(func() {
			selected = picked.Get()
			ColumnBrowser("Browse", columns, &selected)
		})
	}), 600, 300)
	settles(t, tt)
	r := find(t, tt, "budget.xlsx")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	picked.Set([]int{1, -1, -1})
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
	if picked.Peek()[2] != -1 {
		t.Errorf("a file under a new ancestor took the held click: %v", picked.Peek())
	}
}

func TestCopyNeverBecomesAKey(t *testing.T) {
	render := func(view func()) { ui.Render(view, 500, 400, 1) }
	render(func() {
		Storage("Storage", []StoragePart{{Name: "Free", Bytes: 1}}, 10, StorageOptions{})
	})
	render(func() { Compress("Zip", 10, 5, CompressOptions{Before: "Size", After: "Size"}) })
	f := FileItem{Name: "a.txt"}
	choice := ConflictNone
	render(func() {
		Conflict("a.txt", f, f, &choice, ConflictOptions{Yours: "Copy", Theirs: "Copy"})
	})
}

func TestZipListTotals(t *testing.T) {
	opened := -1
	half := []ZipEntry{{Name: "a", Size: math.MaxInt64 / 2, Compressed: math.MaxInt64 / 4}, {Name: "b", Size: math.MaxInt64 / 2, Compressed: math.MaxInt64 / 4}}
	tt := ui.NewTester(padded(func() { ZipList("big.zip", half, &opened, ZipListOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("−50%") {
		t.Errorf("savings %q", tt.Texts())
	}
	panics(t, func() {
		ui.Render(func() {
			ZipList("x", []ZipEntry{{Name: "a", Size: math.MaxInt64}, {Name: "b", Size: 1}}, &opened, ZipListOptions{})
		}, 500, 300, 1)
	})
}

func TestDownloadRowLongWait(t *testing.T) {
	opened := false
	item := FileItem{Name: "archive.tar", Size: 10_000_000_000}
	tt := ui.NewTester(padded(func() { DownloadRow(item, 0, 1, &opened, DownloadRowOptions{}) }), 500, 200)
	settles(t, tt)
	if strings.Contains(strings.Join(tt.Texts(), " "), "-") || !tt.HasText("115740d left") {
		t.Errorf("texts %q", tt.Texts())
	}
	for secs, want := range map[float64]string{45.9: "45s", 724: "12m 4s", 5400: "1h 30m", 1e10: "115740d"} {
		if got := leftText(secs); got != want {
			t.Errorf("leftText(%v) = %q, want %q", secs, got, want)
		}
	}
}

func TestChipsStayInsideAndHover(t *testing.T) {
	long := strings.Repeat("contract", 25)
	flags := []bool{false}
	chosen := -1
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(300), s.Padding(10), s.Gap(8)).Children(func() {
			FileTags("Tags", []string{long}, &flags)
			FileTypeFilter("Types", []TypeCount{{Kind: long, Sample: "a.pdf", Count: 3}}, &chosen)
		})
	}, 600, 300)
	settles(t, tt)
	tag, kind := find(t, tt, long), find(t, tt, long+" 3")
	if tag.X+tag.W > 311 || kind.X+kind.W > 311 {
		t.Errorf("chips run to %v and %v past 310", tag.X+tag.W, kind.X+kind.W)
	}
	tt.MoveTo(ui.Point{X: tag.X + tag.W/2, Y: tag.Y + tag.H/2})
	if !moves(tt, 100*time.Millisecond) {
		t.Error("a tag does not answer hover")
	}
}
