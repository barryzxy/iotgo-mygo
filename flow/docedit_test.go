package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

// boardDoc 返回完整合法画面，含可改标题的节点与可被测试去掉远端的连线。
func boardDoc() *Doc {
	return New("Board", 640, 200).
		Node("amp", ShapeRect).At(10, 10, 180, 180).Title("Driver").
		Node("ant", ShapeRect).At(220, 10, 180, 180).Title("Antenna").
		Link("amp", SideRight, "ant", SideLeft).
		MustDoc()
}

// TestDocUndoKeepsTheHeldScreen 验撤销把画面写回应用持有的 Doc，画布旁无需重绑指针。
func TestDocUndoKeepsTheHeldScreen(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "Renamed"
	doc.Commit()
	if !doc.CanUndo() {
		t.Fatal("a committed change left nothing to step back from")
	}
	held := doc
	if !doc.Undo() {
		t.Fatal("undo refused a state that was waiting")
	}
	if doc != held {
		t.Fatal("undo handed back a different document")
	}
	if got := doc.Nodes[0].Title; got != "Driver" {
		t.Errorf("the rolled-back screen is titled %q", got)
	}
	if !doc.CanRedo() {
		t.Error("stepping back left nothing to step forward to")
	}
}

// TestDocCommitSkipsWhatDidNotChange 验未变更的 Commit 不记状态，编辑器可在每个 handler 后直接 Commit。
func TestDocCommitSkipsWhatDidNotChange(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.Commit()
	if doc.CanUndo() {
		t.Fatal("an unchanged screen was given a state to roll back to")
	}
	doc.NodeByID("amp").Hidden = true
	doc.Commit()
	if !doc.CanUndo() {
		t.Fatal("a real change went unremembered")
	}
}

// TestDocUndoStepsThroughAnUnfinishedScreen 验两编辑之间的无效画面仍可撤销，否则作者困在半成品上。
func TestDocUndoStepsThroughAnUnfinishedScreen(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.Links[0].To = Port{Node: "gone", Side: SideLeft}
	doc.Commit()
	if err := doc.Validate(); err == nil {
		t.Fatal("the broken screen still reads as valid, so this proves nothing")
	}
	if !doc.Undo() {
		t.Fatal("undo refused the screen because it was not valid")
	}
	if err := doc.Validate(); err != nil {
		t.Errorf("rolling back left a screen nobody had made: %v", err)
	}
}

// TestDocUndoRollsFurtherBackThanOnce 验可连续后退，更早状态仍在栈中可再进再退。
func TestDocUndoRollsFurtherBackThanOnce(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "First"
	doc.Commit()
	doc.NodeByID("amp").Title = "Second"
	doc.Commit()
	if !doc.Undo() {
		t.Fatal("the second state would not roll back")
	}
	if got := doc.Nodes[0].Title; got != "First" {
		t.Fatalf("one step back landed on %q", got)
	}
	if !doc.Undo() {
		t.Fatal("the stack gave up after a single roll")
	}
	if got := doc.Nodes[0].Title; got != "Driver" {
		t.Errorf("two steps back landed on %q", got)
	}
	if doc.CanUndo() {
		t.Error("the screen that was opened is rollable past")
	}
	if !doc.Redo() {
		t.Fatal("undoing twice left nothing to redo")
	}
	if got := doc.Nodes[0].Title; got != "First" {
		t.Errorf("redo went to %q", got)
	}
}

// TestDiagramHistoryControlsRollTheScreen 验画布上撤销/重做按钮滚动文档并通知应用，旁面板不再描述过期变更。
func TestDiagramHistoryControlsRollTheScreen(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "Renamed"
	doc.Commit()
	told := 0
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{
			Doc:     doc,
			Options: ViewOptions{EnableHistory: true},
			Change:  func() { told++ },
		})
	}, 400, 200)
	tt.Frame()
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("the screen has no undo square: %v", err)
	}
	tt.Frame()
	if got := doc.Nodes[0].Title; got != "Driver" {
		t.Errorf("the square left the screen titled %q", got)
	}
	if err := tt.Click("Redo"); err != nil {
		t.Fatalf("the screen has no redo square: %v", err)
	}
	tt.Frame()
	if got := doc.Nodes[0].Title; got != "Renamed" {
		t.Errorf("redo left the screen titled %q", got)
	}
	if told != 2 {
		t.Errorf("the app was told %d times about two rolls", told)
	}
	quiet(t, tt)
}

// TestDiagramWallScreenOffersNoUndo 验墙面屏未编排故无撤销，按键不应偷走旁人的变更。
func TestDiagramWallScreenOffersNoUndo(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "Renamed"
	doc.Commit()
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{Doc: doc, Options: ViewOptions{EnableZoom: true, ShowFitButton: true}})
	}, 400, 200)
	tt.Frame()
	if _, ok := tt.Find("Undo"); ok {
		t.Error("the wall screen grew an undo square")
	}
	if _, ok := tt.Find("Zoom in"); !ok {
		t.Error("the wall screen lost the zoom it was asked for")
	}
	quiet(t, tt)
}
