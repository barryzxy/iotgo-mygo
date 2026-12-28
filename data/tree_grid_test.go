package data

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// gNode 是 TreeGrid 那几张表的一行：id 既当 key 也说第一列的字，size 填第二列，
// kids 是本帧带着的孩子，more 说的是「还有没带着的，去问 Load」。
type gNode struct {
	id   string
	size int
	kids []gNode
	more bool
}

// gKey 认一行。
func gKey(n gNode) string { return n.id }

// gridKids 交回一行带着的孩子。nil 与空切片在件里是两件事：nil 是「没带着」，
// 空切片才是「确认它是叶子」，写反了叶子会挂上箭头。
func gridKids(n gNode) []gNode {
	switch {
	case n.more:
		return nil
	case n.kids == nil:
		return []gNode{}
	}
	return n.kids
}

// gridCols 是两列都可排的一张表。
var gridCols = []ui.TableColumn{
	{Title: "Name", ID: "name", Sortable: true},
	{Title: "Size", ID: "size", Width: 70, Sortable: true},
}

// gridWeigh 按列比同层兄弟：size 比数，其余比 id。有列可排就得给它，
// 件在开工前拒掉「能排却没处比」的那张表。
func gridWeigh(col string, a, b gNode) int {
	if col == "size" {
		return a.size - b.size
	}
	return strings.Compare(a.id, b.id)
}

// gridAsked 记 cell 被问到过哪几列，按行归堆。勾选列是幻影前插的，宿主的列序
// 得原样还给它——平移错一格，id 就会画进数字那一列，而屏幕上看着只是两列换了字。
var gridAsked = map[string][]int{}

// gridCell 画宿主给的第 col 列。
func gridCell(n gNode, col int, _ TreeGridCell) {
	if !slices.Contains(gridAsked[n.id], col) {
		gridAsked[n.id] = append(gridAsked[n.id], col)
	}
	if col == 0 {
		ui.Text(n.id)
		return
	}
	ui.Text(fmt.Sprint(n.size))
}

// box 报一颗勾选框在无障碍树里的样子。
func box(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleCheckBox, name)
	if !ok {
		t.Fatalf("%q shows no check box", name)
	}
	return a
}

// tick 点在行上的那颗框。tt.Click 挑的是它先认得的同名元素，而行与它的框同名
// （RowLabel 一处说两遍），所以要按框自己的位置点下去。
func tick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	tt.ClickAt(box(t, tt, name).Bounds.Center())
	tt.Frame()
}

// TestTreeGridFoldsRows 检查箭头的三件事：折的是带着孩子的那一枝，名字跟着
// 开合改口，而没给 Load 的表不许挂出一条永远转完不了的「正在取」。
func TestTreeGridFoldsRows(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "502", size: 11}, {id: "5060", size: 22}}},
		{id: "Drives", size: 3, more: true},
	}
	open := ui.NewSet[string]("Ports")
	var folded []string
	picked := ""
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			HasKids:  func(n gNode) bool { return n.more },
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Folded:   func(k string, on bool) { folded = append(folded, fmt.Sprintf("%s=%t", k, on)) },
			Picked:   func(k string) { picked = k },
		})
	}, 500, 400)
	if !tt.HasText("502") {
		t.Fatalf("the open branch shows no rows: %q", tt.Texts())
	}
	// Drives 只是宿主说「还能展开」，件没有取处可问：这时候挂一行「正在取」
	// 就是在骗等它落定的人。
	if tt.HasText("Loading") {
		t.Errorf("a branch with nowhere to load from says it is loading")
	}
	before := baseline()
	click(t, tt, "Collapse Ports")
	if open.Has("Ports") || tt.HasText("502") {
		t.Errorf("the arrow left the branch open: %q", tt.Texts())
	}
	if len(folded) != 1 || folded[0] != "Ports=false" {
		t.Errorf("folding reported %q, want Ports=false", folded)
	}
	cues(t, before, sound.Toggle)
	// 合着的行上那颗得改口叫展开：写着「展开拓扑」的按钮已经在摊着，是谎话。
	if !tt.HasText("Expand Ports") {
		t.Errorf("the shut row still names its arrow Collapse: %q", tt.Texts())
	}
	click(t, tt, "Expand Drives")
	if len(folded) != 2 || folded[1] != "Drives=true" {
		t.Errorf("opening Drives reported %q, want Drives=true", folded)
	}
	if tt.HasText("Loading") || tt.HasText("Could not load children") {
		t.Errorf("expanding with no Load to ask drew a status row: %q", tt.Texts())
	}
	// 键盘与点箭头报的是同一个 Folded：左右折或开光标那一行，叶子不认识这两个键。
	click(t, tt, "Expand Ports")
	tt.Frame()
	click(t, tt, "502")
	if picked != "502" {
		t.Fatalf("clicking a row left the cursor on %q", picked)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if picked != "Ports" {
		t.Fatalf("KeyUp left the cursor on %q, want the branch", picked)
	}
	folded = nil
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if open.Has("Ports") || tt.HasText("502") || len(folded) != 1 || folded[0] != "Ports=false" {
		t.Fatalf("Left did not fold the row the cursor is on: open %v, %q", open.PeekHas("Ports"), folded)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !open.Has("Ports") || tt.HasText("Loading") {
		t.Errorf("Right did not open it again: %q", tt.Texts())
	}
	// 已经摊着的行再按 Right 不重复折叠：那一下归光标，不归件。
	folded = nil
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if len(folded) != 0 {
		t.Errorf("Right on an open branch reported %q, want nothing", folded)
	}
	// 叶子那一行不认识左右键：按下去不能把父亲折掉。
	click(t, tt, "502")
	tt.Frame()
	folded = nil
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if len(folded) != 0 || !open.Has("Ports") {
		t.Errorf("the leaf's arrows folded something: %q, open %v", folded, open.PeekHas("Ports"))
	}
	// shift 加箭头一整枝一起动：深处的枝不必一枝按一遍。
	click(t, tt, "Ports")
	tt.Frame()
	folded = nil
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Frame()
	if open.Has("Ports") {
		t.Errorf("shift+Left left the branch open")
	}
	if !slices.Contains(folded, "Ports=false") {
		t.Errorf("shift+Left reported %q, want the branch among them", folded)
	}
	quiet(t, tt)
}

// TestTreeGridChecksCascade 检查三态勾选：勾父带一整枝，孩子全勾了父才算勾，
// 半勾报 mixed，全选连折叠着没摊出来的孩子一起算，而折叠不清勾选的账。
func TestTreeGridChecksCascade(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "502", size: 11}, {id: "5060", size: 22}}},
		{id: "Drives", size: 3, kids: []gNode{{id: "C:", size: 40}, {id: "D:", size: 50}}},
	}
	open := ui.NewSet[string]("Ports")
	sel := ui.NewSet[string]()
	heard := 0
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			Selected: sel,
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Checked:  func() { heard++ },
		})
	}, 500, 400)
	// Drives 折叠着但带着孩子：屏幕上只有 Ports 那一枝，账上却是整张表。
	if !tt.HasText("502") || tt.HasText("C:") {
		t.Fatalf("start rows: %q", tt.Texts())
	}
	for k := range gridAsked {
		delete(gridAsked, k)
	}
	before := baseline()
	tick(t, tt, "Ports")
	if !sel.Has("Ports") || !sel.Has("502") || !sel.Has("5060") || sel.Len() != 3 {
		t.Fatalf("checking a parent left %v", sel.PeekKeys())
	}
	if heard != 1 {
		t.Errorf("Checked ran %d times, want once", heard)
	}
	cues(t, before, sound.Toggle)
	if !box(t, tt, "Ports").Checked {
		t.Error("the checked parent reads as unchecked")
	}
	tick(t, tt, "Ports")
	if sel.Len() != 0 {
		t.Fatalf("unchecking a parent left %v", sel.PeekKeys())
	}
	// 只勾一个孩子：父行不进集合，但要说「勾了一半」。
	tick(t, tt, "502")
	if !sel.Has("502") {
		t.Fatalf("the box click checked nothing: %v", sel.PeekKeys())
	}
	if sel.Has("Ports") {
		t.Errorf("one child checked pulled the parent in: %v", sel.PeekKeys())
	}
	if a := box(t, tt, "Ports"); !a.Mixed {
		t.Errorf("a half-checked branch does not read as mixed: %+v, set %v", a, sel.PeekKeys())
	}
	// 表头那颗一次勾满。用折叠着的那些也算：只勾屏幕上那几行的话，
	// normalize 会把父亲退回去，全选看着就像只勾了一半。
	tick(t, tt, "Select all rows")
	for _, k := range []string{"Ports", "502", "5060", "Drives", "C:", "D:"} {
		if !sel.Has(k) {
			t.Errorf("%s left out of select all: %v", k, sel.PeekKeys())
		}
	}
	if !box(t, tt, "Select all rows").Checked {
		t.Error("every branch in, the header box still reads as not checked")
	}
	tick(t, tt, "Select all rows")
	if sel.Len() != 0 {
		t.Errorf("the second press left %v", sel.PeekKeys())
	}
	// 账记在 key 上，不是记在屏幕上：折上一枝不丢它孩子的勾选，全勾的父行仍在集合里。
	tick(t, tt, "502")
	tick(t, tt, "5060")
	if !sel.Has("Ports") {
		t.Fatalf("both children checked left the parent out: %v", sel.PeekKeys())
	}
	click(t, tt, "Collapse Ports")
	if !sel.Has("502") || !sel.Has("5060") || !sel.Has("Ports") {
		t.Errorf("folding cleared the checks: %v", sel.PeekKeys())
	}
	if box(t, tt, "Ports").Mixed {
		t.Error("a fully checked branch reads as mixed once its children are out of sight")
	}
	// 幻影列占的是它自己那一格：宿主的 cell 仍只被问到 0 与 1。
	for k, cols := range gridAsked {
		if !slices.Equal(cols, []int{0, 1}) {
			t.Errorf("%s was asked for columns %v, want 0 and 1", k, cols)
		}
	}
	quiet(t, tt)
}

// TestTreeGridRefusesBadShapes 检查开工前就该拒掉的那几张表：没有标签的行没法
// 折也没法勾，没有展开集没人持有开合，占掉勾选列名字的列会和件抢同一条记录。
func TestTreeGridRefusesBadShapes(t *testing.T) {
	nodes := []gNode{{id: "a", size: 1}}
	base := func() TreeGridOptions[gNode, string] {
		return TreeGridOptions[gNode, string]{
			Expanded: ui.NewSet[string](), RowLabel: func(n gNode) string { return n.id },
		}
	}
	panics(t, "no row label", func() {
		o := base()
		o.RowLabel = nil
		render(func() { TreeGrid("x", nodes, gKey, gridKids, gridCols, gridCell, o) })
	})
	panics(t, "no expanded set", func() {
		o := base()
		o.Expanded = nil
		render(func() { TreeGrid("x", nodes, gKey, gridKids, gridCols, gridCell, o) })
	})
	panics(t, "sortable without Compare", func() {
		o := base()
		render(func() { TreeGrid("x", nodes, gKey, gridKids, gridCols, gridCell, o) })
	})
	panics(t, "check id as column id", func() {
		o := base()
		o.Compare = gridWeigh
		cols := append([]ui.TableColumn{{Title: "Pick", ID: treeGridCheckID}}, gridCols...)
		render(func() { TreeGrid("x", nodes, gKey, gridKids, cols, gridCell, o) })
	})
	panics(t, "check id as column title", func() {
		o := base()
		o.Compare = gridWeigh
		cols := append([]ui.TableColumn{{Title: treeGridCheckID}}, gridCols...)
		render(func() { TreeGrid("x", nodes, gKey, gridKids, cols, gridCell, o) })
	})
}
