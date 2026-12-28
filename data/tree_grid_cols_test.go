package data

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// headBox 报一列表头那一格的方块。拖列宽的那条边、比列在不在位，都得按表头的格子量：
// 标题文字自己的方块比格子窄一截，按文字的右边缘下手的指针会落在格子当中。
func headBox(t *testing.T, tt *ui.Tester, title string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleColumnHeader, title)
	if !ok {
		t.Fatalf("%q shows no column header", title)
	}
	return a.Bounds
}

// markCell 把两列标成认得出的串：换了列序也能一眼看出哪一格画在哪一列下面，
// 不必去猜「7」是不是「27」的子串。
func markCell(n gNode, col int, _ TreeGridCell) {
	if col == 0 {
		ui.Text("N:" + n.id)
		return
	}
	ui.Text(fmt.Sprintf("S:%d", n.size))
}

// TestTreeGridColumnsStayHostOwned 检查列的账记在宿主的列 ID 上：拖表头末边写回的是
// 「size」这一格，件自己那颗幻影勾选列不进去；宿主把列序递回来时画面上换位置，
// cell 收下的却仍是声明时的下标，重挂一次也照着宿主那份画。
func TestTreeGridColumnsStayHostOwned(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 7, kids: []gNode{{id: "502", size: 3}, {id: "5060", size: 5}}},
		{id: "Drives", size: 9},
	}
	open := ui.NewSet[string]("Ports")
	sel := ui.NewSet[string]()
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	on := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Show(on, func() {
			TreeGrid("Devs", nodes, gKey, gridKids, gridCols, markCell, TreeGridOptions[gNode, string]{
				Expanded: open,
				Selected: sel,
				RowLabel: func(n gNode) string { return n.id },
				Compare:  gridWeigh,
				Columns:  layout,
			})
		})
	}, 520, 400)
	name, size := headBox(t, tt, "Name"), headBox(t, tt, "Size")
	if name.X >= size.X {
		t.Fatalf("the columns came out name %v, size %v", name.X, size.X)
	}
	// 勾选列定宽又钉住，拖别的列的边不该替它记一笔：幻影挤进宿主的账，换页回来就会
	// 多出没人写过的一格。
	before := baseline()
	edge := size.X + size.W - 2
	at := ui.Point{X: edge, Y: size.Center().Y}
	tt.Press(at, 0)
	at.X += 20
	tt.MoveTo(at)
	tt.Release(at)
	tt.Frame()
	got := layout.Peek()
	if got.Widths["size"] <= 70 {
		t.Fatalf("dragging the edge saved %+v, want size wider than the 70 it started at", got)
	}
	if _, bad := got.Widths[treeGridCheckID]; bad || slices.Contains(got.Order, treeGridCheckID) {
		t.Errorf("the phantom check column took a place in the host layout: %+v", got)
	}
	// 表头确实跟着变宽：拖过头的份额会被内核按剩下的空间钳回来，所以这里量的是
	// 「比原来宽」而不是「正好等于松手那一下的数」——那道算法归 table，件不该替它担保。
	wide := headBox(t, tt, "Size").W
	if wide <= size.W {
		t.Fatalf("the header stayed %v wide after a drag the host was told %v", size.W, got.Widths["size"])
	}
	cues(t, before)
	// 重挂一轮：没有 Columns 的表在这里就回原样了，因为内核每次装配都重建 tableCore。
	on.Set(false)
	tt.Frame()
	on.Set(true)
	tt.Frame()
	if w := headBox(t, tt, "Size").W; w != wide {
		t.Fatalf("remounting went from the dragged %v wide to %v, host holds %+v", wide, w, got)
	}
	// 宿主自己写列序（把存过的那份递回来）：位置跟着换，但 cell 收下的仍是声明的下标——
	// 件前插的勾选列占的是它自己那一格，平移错一位就会把 id 画进数字那一列。
	layout.Set(ui.TableLayout{Order: []string{"size", "name"}, Widths: got.Widths})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	name, size = headBox(t, tt, "Name"), headBox(t, tt, "Size")
	if size.X >= name.X {
		t.Fatalf("the order the host wrote left name at %v, size at %v", name.X, size.X)
	}
	idBox, numBox := find(t, tt, "N:Ports"), find(t, tt, "S:7")
	if idBox.X < name.X || idBox.X >= name.X+name.W {
		t.Errorf("the name cell sits at %v, outside the Name header %v", idBox, name)
	}
	if numBox.X < size.X || numBox.X >= size.X+size.W {
		t.Errorf("the size cell sits at %v, outside the Size header %v", numBox, size)
	}
	if box := box(t, tt, "Ports"); box.Bounds.X >= size.X {
		t.Errorf("the check box moved into the host's columns: %v against size at %v", box.Bounds.X, size.X)
	}
	settles(t, tt, "columns")
}
