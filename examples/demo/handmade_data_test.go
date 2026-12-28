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
