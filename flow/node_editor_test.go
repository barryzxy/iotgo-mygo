package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestNodeEditorInputKeepsNoElement 守卫一个崩溃回归：输入回调曾用捕获的
// canvas ui.Element 句柄调 SetChanged/Shortcut，事件在后续帧投递时即 panic
// "element from pass N used in pass N; keep a ui.Handle instead"。拖动、滚轮、
// 撤销都只该改状态并 return true，由 MyGo 自动请求新帧。
func TestNodeEditorInputKeepsNoElement(t *testing.T) {
	g := twoNodes()
	g.Reset(64)
	tt := uitest.Open(t, func() {
		NodeEditor("节点编辑", g, NodeEditorOptions{Height: 300})
	}, 400, 300)
	pressXY(tt, 50, 20)
	moveXY(tt, 70, 30)
	tt.Frame()
	moveXY(tt, 90, 40)
	releaseXY(tt, 90, 40)
	if g.Nodes[0].X == 0 {
		t.Fatal("drag did not move the node")
	}
	tt.Scroll(pt(200, 150), 0, 24)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	if g.Nodes[0].X != 0 {
		t.Fatalf("undo gave x=%v, want 0", g.Nodes[0].X)
	}
	quiet(t, tt)
}
