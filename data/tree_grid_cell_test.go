package data

import (
	"errors"
	"fmt"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// rowFaceCell 把一行的状态写成一句话，全靠件递来的 ctx 读数：这张表要看的正是
// 「宿主要在一格里写状态时问得到问不到」，所以四个读数各占一种脸。
func rowFaceCell(n gNode, col int, ctx TreeGridCell) {
	if col != 0 {
		ui.Text(fmt.Sprint(n.size))
		return
	}
	// 读数一律读进绑定：视图只装配一轮，装配时取一次的话取子落定也不会换脸。
	ui.Text(func() string {
		switch {
		case ctx.Loading():
			return n.id + ":loading"
		case ctx.LoadError():
			return n.id + ":failed"
		case ctx.Expanded():
			return n.id + ":open"
		case ctx.HasChildren():
			return n.id + ":branch"
		}
		return n.id + ":leaf"
	})
}

// TestTreeGridCellReportsRowState 检查递给 cell 的那四个读数：没摊开的枝不报「取子中」，
// 在途时报 Loading，落定后跟着展开，取失败报 LoadError。
func TestTreeGridCellReportsRowState(t *testing.T) {
	s := newSource()
	s.answer([]gNode{{id: "502", size: 11}}, nil)
	s.answer(nil, errors.New("off the bus"))
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodesWithLeaf(), gKey, gridKids, gridCols, rowFaceCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			HasKids:  func(n gNode) bool { return n.more },
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Load:     s.Load,
		})
	}, 500, 400)
	// 带着孩子的叶子什么都不是：children 交回空切片才叫「确认它是叶子」。
	if !tt.HasText("Loose:leaf") {
		t.Fatalf("a leaf did not read itself as one: %q", tt.Texts())
	}
	if tt.HasText("Ports:loading") || !tt.HasText("Ports:branch") {
		t.Errorf("a shut branch reports its own state wrong: %q", tt.Texts())
	}
	click(t, tt, "Expand Ports")
	began(t, s, 1)
	if !tt.HasText("Ports:loading") {
		t.Errorf("the cell says nothing while the branch is in flight: %q", tt.Texts())
	}
	s.let(1)
	lands(t, tt, func() bool { return tt.HasText("Ports:open") })
	// 取子失败那一枝留一张失败脸：重试那一下由行区画，但宿主也想在自己的格子里说话。
	click(t, tt, "Expand Drives")
	began(t, s, 2)
	s.let(2)
	lands(t, tt, func() bool { return tt.HasText("Drives:failed") })
	settles(t, tt, "格子读数")
}

// nodesWithLeaf 是那三行：两枝等着取子，一行确认过没有孩子。
func nodesWithLeaf() []gNode {
	return []gNode{
		{id: "Ports", size: 2, more: true},
		{id: "Drives", size: 1, more: true},
		{id: "Loose", size: 5},
	}
}
