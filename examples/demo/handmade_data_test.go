package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// handTick 点在行上那颗勾选框。tt.Click 挑的是它先认得的同名元素，而行与它的框同名
// （RowLabel 一处说两遍），所以要按框自己的位置点下去。
func handTick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleCheckBox, name)
	if !ok {
		t.Fatalf("%q 那一行没有勾选框：%q", name, tt.Texts())
	}
	tt.ClickAt(a.Bounds.Center())
	tt.Advance(20 * time.Millisecond)
}

// handLands 一遍遍让画面转起来，直到后台取子的答案落到行上。有上限：等不到就报，
// 不拿整包陪一条永远不来的答案。取子跑在别的 goroutine 里，只 Frame 一次测的是
// 「点下去了」，测不到「答案回来了」。
func handLands(t *testing.T, tt *ui.Tester, cond func() bool) {
	t.Helper()
	for range 200 {
		if cond() {
			return
		}
		tt.Advance(5 * time.Millisecond)
		tt.Frame()
	}
	t.Fatalf("取子的答案一直没上屏：%q", tt.Texts())
}

// handSettle 让移动动画走完再点下一处：TreeView 的开合是把行滑到新位置，只走 tap 自带
// 那 20ms 的话上下两行还叠在一起，测试点下去落在别的那一行上，报回来的是「被别的元素
// 盖住了」而不是没接上。签名与库里各包的 settles 同一形状：动画该不该在这一笔之后停
// 下来，这里也一并断掉，落不定的那种留在原地让下一条检查报成看不懂的错。
func handSettle(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.Animating() {
		t.Errorf("%s: 移动动画一直没收口", what)
	}
}

// checkHandTreeGrid 断的是这张示例交给宿主的四样东西都在宿主手里：勾选写进宿主的
// 集合、折叠写进宿主的集合、排序写进宿主的指针、换根改的是宿主的信号。件自己不留账，
// 接错任何一处，屏幕上要么不动要么当场 panic。
//
// 深一层那条长标签会不会被列宽吃掉，这里断不了：省略号是画出来的，无障碍树与测试都
// 读不到——要看得把示例页打开用眼睛验（build/stills 或 make demo）。
func checkHandTreeGrid(t *testing.T, tt *ui.Tester) {
	// 开局那一枝是带着孩子摊开的：roots 给信号、children 读本帧的孩子，两处接错这里就红。
	if !tt.HasExactText("网关-a") {
		t.Fatalf("摊开那一枝没画出行：%q", tt.Texts())
	}
	if !tt.HasExactText("勾几行看看这个月的账") {
		t.Errorf("空选择时页脚没答那句提示：%q", tt.Texts())
	}
	// 勾一行叶子：宿主的集合进了一名，Checked 报了一次。
	handTick(t, tt, "缓存集群")
	if handData.sel.Len() != 1 || !handData.sel.Has("缓存集群") {
		t.Errorf("勾完一行而宿主的集合是 %v，想要只有缓存集群", handSelKeys())
	}
	if handData.checked != 1 {
		t.Errorf("Checked 报了 %d 次，想要 1", handData.checked)
	}
	// 表头那颗全选把已知的每一行都收进来：三根加摊开那一枝的两个孩子。
	tap(t, tt, "全选这些行")
	if handData.sel.Len() != 5 {
		t.Errorf("全选之后集合里有 %d 名，想要 5：%v", handData.sel.Len(), handSelKeys())
	}
	if !handData.sel.Has("API 网关") || !handData.sel.Has("网关-a") {
		t.Errorf("全选漏了父行或它的孩子：%v", handSelKeys())
	}
	if handData.checked != 2 {
		t.Errorf("全选之后 Checked 累计 %d 次，想要 2", handData.checked)
	}
	// 橡皮擦只撤勾选：清空之后行还在表上，一个数据都没动。
	tap(t, tt, "清空勾选")
	if handData.sel.Len() != 0 {
		t.Errorf("清空之后集合里还剩 %v", handSelKeys())
	}
	if !tt.HasExactText("缓存集群") || !tt.HasExactText("API 网关") {
		t.Errorf("撤掉勾选把行也撤了：%q", tt.Texts())
	}
	if handData.checked != 3 {
		t.Errorf("清空之后 Checked 累计 %d 次，想要 3", handData.checked)
	}
	// 点表头排序写回宿主的 Sort 指针：列名得是宿主 cols 里那一个，幻影勾选列没把列位挪错。
	tap(t, tt, "月费")
	if handData.sort.Column != "cost" {
		t.Errorf("点「月费」之后排序是 %+v，想要列名 cost", handData.sort)
	}
	// 懒加载那一枝：折叠先把账记到宿主，取子在后台跑，答案回来才上屏。
	tap(t, tt, "展开 数据平台")
	if !handData.open.Has("数据平台") {
		t.Errorf("点了箭头而宿主的展开集合没收下这一枝：%v", handExpandedKeys())
	}
	if handData.folded != "数据平台=true" {
		t.Errorf("Folded 报的是 %q，想要 数据平台=true", handData.folded)
	}
	handLands(t, tt, func() bool { return tt.HasExactText("ingest 节点") })
	if handData.loaded != "数据平台" {
		t.Errorf("取子落定之后 Loaded 报的是 %q，想要 数据平台", handData.loaded)
	}
	// 换根：roots 收的是 ui.ListValue，不重挂整件就得换脸——旧根退场，新根上屏。
	tap(t, tt, "换成测试环境的账")
	if !tt.HasExactText("沙箱网关") {
		t.Errorf("换了根行而新账没上屏：%q", tt.Texts())
	}
	if tt.HasExactText("缓存集群") {
		t.Errorf("换了根行而旧账还赖在屏上：%q", tt.Texts())
	}
	if got := handData.roots.Peek(); len(got) != 2 || got[0].Name != "沙箱网关" {
		t.Errorf("换完根 roots 里是 %d 行，想要两行且沙箱网关打头", len(got))
	}
}

// handSelKeys 抄一份宿主的勾选集合给失败信息用：ui.Set 没有 String，直接打印 %v 只能
// 看到指针，报出来等于没报。（包里的 handOpen 是锚点菜单那个布尔，别再占这个名字。）
func handSelKeys() []string {
	return handData.sel.PeekKeys()
}

// handExpandedKeys 同上，抄的是展开集合。
func handExpandedKeys() []string {
	return handData.open.PeekKeys()
}

// checkHandTreeView 断的是这棵树交给宿主的那三样都在宿主手里：开合计进宿主的集合、
// 光标写进宿主的信号、现取的孩子落在宿主的账上。引导线那些墨归 data 包的
// TestTreeViewGuideLines 管（示例测试里算不出一条一 DIP 宽的线该落在哪个像素上），
// 这里只断「关掉它这棵树还画得出来、且仍认宿主那一张集合」。
func checkHandTreeView(t *testing.T, tt *ui.Tester) {
	// 开局摊着的那两枝：COM3 开着，所以第三层那一行在屏上；两个接错这里就红。
	if !tt.HasExactText("收发") {
		t.Fatalf("摊开那一枝没画出行：%q", tt.Texts())
	}
	// 箭头报的是本行的名字，与 TreeGrid 同一口径；折下去既改宿主的集合也报一次 Folded。
	tap(t, tt, "收起 COM3")
	handSettle(t, tt, "折上 COM3")
	if handTree.open.Has("COM3") {
		t.Errorf("点了箭头而宿主的集合还收着这一枝：%v", handTree.open.PeekKeys())
	}
	if handTree.folded != "COM3=false" {
		t.Errorf("Folded 报的是 %q，想要 COM3=false", handTree.folded)
	}
	if tt.HasExactText("收发") {
		t.Errorf("折下去之后那一枝还在：%q", tt.Texts())
	}
	// 光标：点一行写进宿主给的那个信号，Picked 跟着报。
	tap(t, tt, "存储")
	if handTree.picked != "存储" || handTree.chosen.Peek() != "存储" {
		t.Errorf("点完一行而光标是 %q / %q，想要存储", handTree.picked, handTree.chosen.Peek())
	}
	// 回车交出这一行的 key：件不替宿主分辨文件夹与叶子。
	tt.Key(0, ui.KeyEnter)
	tt.Advance(20 * time.Millisecond)
	if handTree.sent != "存储" {
		t.Errorf("Enter 交了 %q，想要存储", handTree.sent)
	}
	// 现取那一枝：起手只有箭头没有孩子，摊开那一刻宿主把账填上、推一格信号。
	tap(t, tt, "展开 COM4")
	handLands(t, tt, func() bool { return tt.HasExactText("COM4 · 仪表") })
	handSettle(t, tt, "摊开 COM4")
	if !handTree.open.Has("COM4") || handTree.folded != "COM4=true" {
		t.Errorf("取完子之后宿主的账是 open %v、folded %q", handTree.open.PeekKeys(), handTree.folded)
	}
	// 换选项不是重挂整件：引导线关掉之后行还在，开合仍读同一张集合。
	tap(t, tt, "去掉引导线")
	if !tt.HasExactText("存储") || !tt.HasExactText("COM4 · 仪表") {
		t.Errorf("关掉引导线把树也弄没了：%q", tt.Texts())
	}
	if !handTree.open.Has("COM4") {
		t.Errorf("重装之后开合不认宿主的集合：%v", handTree.open.PeekKeys())
	}
}
