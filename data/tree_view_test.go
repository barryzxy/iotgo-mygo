package data

import (
	"fmt"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// viewKids 交回一行本帧带着的孩子。与 TreeGrid 那张表不同，这里 nil 就是「它是叶子」：
// 内核把非 nil 的空切片读成「有个空文件夹」，写反了每片叶子都挂上一支转不动的箭头。
func viewKids(n gNode) []gNode { return n.kids }

// viewText 是宿主画的一行：缩进、箭头、引导线都由件铺好，这里只写这一行的字。
func viewText(n gNode, _ ui.TreeRow) { ui.Text(n.id) }

// rowRect 按无障碍树取一行的矩形。引导线是绝对定位铺在行里的，量的是行的左边与行高，
// 而 find 取到的是文字那一格——文字在行里居中，拿它的 y 当中线要差几像素。
func rowRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("%q shows no tree row", name)
	}
	return a.Bounds
}

// inked 报告第 x 列从 y0 到 y1 之间有没有 k 色的墨。引导线只有一 DIP 宽，所以问的是一条
// 窄列而不是一个方块：整块扫会把行的边框与落在里面的字一并算成「有线」。
func inked(tt *ui.Tester, x, y0, y1 int, k style.Color) bool {
	img := tt.Image()
	for y := y0; y < y1; y++ {
		for _, at := range []int{x - 1, x, x + 1} {
			if p := img.RGBAAt(at, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
				return true
			}
		}
	}
	return false
}

// TestTreeViewFoldsRows 检查箭头与开合的账：折的是摊着那一枝，名字跟着开合改口，宿主
// 直接往集合里写的那一下也算一次开合，而刚装配好那一下不许把起手摊着的枝报成「刚打开」。
func TestTreeViewFoldsRows(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", kids: []gNode{{id: "502"}, {id: "5060"}}},
		{id: "Drives", kids: []gNode{{id: "C:"}}},
	}
	open := ui.NewSet[string]("Ports")
	chosen := ui.NewSignal("")
	var folded []string
	picked, sent := "", ""
	tt := uitest.Open(t, func() {
		TreeView("Devs", nodes, gKey, viewKids, viewText, TreeViewOptions[gNode, string]{
			Expanded: open, Chosen: chosen, RowLabel: func(n gNode) string { return n.id },
			Folded:    func(k string, on bool) { folded = append(folded, fmt.Sprintf("%s=%t", k, on)) },
			Picked:    func(k string) { picked = k },
			Submitted: func(k string) { sent = k },
		})
	}, 500, 400)
	// 起手摊着的那些枝不算一次开合：ui.Watch 头一趟 apply 照跑，prev 又是零值，
	// 不跳过第一趟的话，懒交出孩子的宿主一上屏就把每枝都重取一遍。
	if len(folded) != 0 {
		t.Fatalf("the first frame reported %q", folded)
	}
	// 箭头报的是本行的名字，与 Tree、TreeGrid 同一口径：一列都叫「展开」的按钮对读屏
	// 等于没有名字。而 Prefix 收不到 item，这个名字是行函数在同一趟里递过来的。
	if !tt.HasText("Collapse Ports") || !tt.HasText("Expand Drives") {
		t.Errorf("the arrows do not name their rows: %q", tt.Texts())
	}
	// 行本身仍要说它摊开着：原生把 AccessExpanded 挂在行上，件自绘箭头不该把它弄丢。
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Ports"); !ok || !a.Expanded {
		t.Errorf("the open row does not read as expanded: %+v", a)
	}
	// 先把光标放到这一枝上再点箭头：折一行不会顺带改选中，声音那笔账才对得干净。
	click(t, tt, "Ports")
	if picked != "Ports" {
		t.Fatalf("clicking a row left the cursor on %q", picked)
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
	if tt.HasText("Collapse Ports") {
		t.Errorf("the shut row still calls its arrow Collapse: %q", tt.Texts())
	}
	// 宿主自己写集合也算一次开合：只装配一次的视图认不出集合变了，这句话是它唯一的把手。
	folded = nil
	open.Add("Drives")
	tt.Frame()
	if !tt.HasText("C:") || len(folded) != 1 || folded[0] != "Drives=true" {
		t.Errorf("the host opening a branch reported %q, want Drives=true, rows %q", folded, tt.Texts())
	}
	// 回车交出这一行的 key：在树眼里文件夹与叶子只是有没有孩子的行，怎么区分归宿主问自己的孩子。
	// 挑 C: 而不是 502：上面刚把 Ports 折上，那一行已经不在视口里了。
	click(t, tt, "C:")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sent != "C:" {
		t.Errorf("Enter submitted %q, want C:", sent)
	}
	quiet(t, tt)
}

// TestTreeViewHoldsItsOwnCursor 检查没给 Chosen 的那一棵：原生只在「这列表会选东西」的
// 时候才认左右键，件不自己留一个光标就做成一棵键盘折不动的树。
func TestTreeViewHoldsItsOwnCursor(t *testing.T) {
	nodes := []gNode{{id: "Ports", kids: []gNode{{id: "502"}}}}
	open := ui.NewSet[string]("Ports")
	folded := 0
	tt := uitest.Open(t, func() {
		TreeView("Devs", nodes, gKey, viewKids, viewText, TreeViewOptions[gNode, string]{
			Expanded: open, RowLabel: func(n gNode) string { return n.id },
			Folded: func(string, bool) { folded++ },
		})
	}, 500, 400)
	click(t, tt, "Ports")
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if open.Has("Ports") || tt.HasText("502") || folded != 1 {
		t.Fatalf("Left folded nothing: open %v, %q, %d reports", open.PeekHas("Ports"), tt.Texts(), folded)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !open.Has("Ports") || !tt.HasText("502") || folded != 2 {
		t.Errorf("Right did not open it again: %q, %d reports", tt.Texts(), folded)
	}
	quiet(t, tt)
}

// TestTreeViewGuideLines 检查引导线的收口：同一枝里中间那一行线走满整行，最后一行停在中线
// 并补一横接进箭头那一格；把最后一行的孩子摊开，它得自己接下去——行是按 key 复用的，
// 这句话不读在集合上就没人替它重画。
func TestTreeViewGuideLines(t *testing.T) {
	nodes := []gNode{{id: "Root", kids: []gNode{
		{id: "mid"},
		{id: "last", kids: []gNode{{id: "deep"}}},
	}}}
	open := ui.NewSet[string]("Root")
	tt := uitest.Open(t, func() {
		TreeView("Tree", nodes, gKey, viewKids, viewText, TreeViewOptions[gNode, string]{
			Expanded: open, RowLabel: func(n gNode) string { return n.id },
		})
	}, 500, 400)
	th := ui.LightTheme()
	// 线落在祖先那一格箭头的中心：行横向内衬加半个箭头格，与件定的是同一个式子。
	x := int(rowRect(t, tt, "mid").X) + int(th.Space(2)+th.Space(4)/2)
	a := rowRect(t, tt, "mid")
	b := rowRect(t, tt, "last")
	mid, h := int(a.H)/2, int(a.H)
	ay, by := int(a.Y), int(b.Y)
	if !inked(tt, x, ay+2, ay+mid-2, th.Border) || !inked(tt, x, ay+mid+3, ay+h-3, th.Border) {
		t.Errorf("a middle row's guide does not run the full height at x=%d", x)
	}
	if !inked(tt, x, by+2, by+mid-2, th.Border) {
		t.Errorf("the last row's guide is missing above the mid at x=%d", x)
	}
	if inked(tt, x, by+mid+3, by+h-3, th.Border) {
		t.Errorf("the last row's guide hangs into the next section at x=%d", x)
	}
	// 摊开最后一行的孩子：它不再是这一枝的最后一行，下半段得长出线来。
	click(t, tt, "Expand last")
	if !tt.HasText("deep") {
		t.Fatalf("the arrow on the last row did not open it: %q", tt.Texts())
	}
	settles(t, tt, "the last row opened")
	if !inked(tt, x, by+mid+3, by+h-3, th.Border) {
		t.Errorf("the guide did not follow the row's own branch opening at x=%d", x)
	}
}

// TestTreeViewRefusesBadShapes 检查开工前就该拒掉的那几样：没有展开集没人持有开合，
// 没有行名读屏认不出这一行是谁，而整棵树上撞名的两行会把选中、展开与引导线一起带歪。
func TestTreeViewRefusesBadShapes(t *testing.T) {
	one := []gNode{{id: "a"}}
	base := func() TreeViewOptions[gNode, string] {
		return TreeViewOptions[gNode, string]{
			Expanded: ui.NewSet[string](), RowLabel: func(n gNode) string { return n.id },
		}
	}
	panics(t, "no label", func() {
		render(func() { TreeView("", one, gKey, viewKids, viewText, base()) })
	})
	panics(t, "no expanded set", func() {
		o := base()
		o.Expanded = nil
		render(func() { TreeView("x", one, gKey, viewKids, viewText, o) })
	})
	panics(t, "no row label", func() {
		o := base()
		o.RowLabel = nil
		render(func() { TreeView("x", one, gKey, viewKids, viewText, o) })
	})
	panics(t, "twin roots", func() {
		render(func() {
			TreeView("x", []gNode{{id: "a"}, {id: "a", kids: []gNode{{id: "b"}}}}, gKey, viewKids, viewText, base())
		})
	})
	panics(t, "one row under two parents", func() {
		render(func() {
			TreeView("x", []gNode{{id: "p", kids: []gNode{{id: "z"}}}, {id: "q", kids: []gNode{{id: "z"}}}},
				gKey, viewKids, viewText, base())
		})
	})
	panics(t, "no key", func() {
		render(func() { TreeView("x", one, nil, viewKids, viewText, base()) })
	})
}
