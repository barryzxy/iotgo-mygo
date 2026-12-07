package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// 验画布点选的声响跟着选中集走：换上人响一次，再点同一个不动声色。
func TestCanvasPickSounds(t *testing.T) {
	g := twoNodes()
	g.Reset(64)
	var st *EditorState
	tt := editorWith(t, g, &st, func(s *EditorState) {})
	tt.Frame()
	before := baseline()
	pressXY(tt, 50, 20)
	tt.Frame()
	releaseXY(tt, 50, 20)
	tt.Frame()
	if got := st.Selected(); got != "a" {
		t.Fatalf("the press selected %q, want a", got)
	}
	cues(t, before, sound.Select)
	before = baseline()
	pressXY(tt, 50, 20)
	tt.Frame()
	releaseXY(tt, 50, 20)
	tt.Frame()
	cues(t, before)
	quiet(t, tt)
}

// 验节点真的离开原位才落地有声；空处按下拖动只是平移，一路不出声。
func TestCanvasMoveSounds(t *testing.T) {
	g := twoNodes()
	g.Reset(64)
	var st *EditorState
	tt := editorWith(t, g, &st, func(s *EditorState) {})
	tt.Frame()
	before := baseline()
	pressXY(tt, 50, 20)
	tt.Frame()
	moveXY(tt, 150, 90)
	tt.Frame()
	releaseXY(tt, 150, 90)
	tt.Frame()
	if g.Nodes[0].X == 0 {
		t.Fatal("the drag did not move the node at all")
	}
	cues(t, before, sound.Select, sound.Drop)
	before = baseline()
	pressXY(tt, 200, 200)
	tt.Frame()
	moveXY(tt, 240, 240)
	tt.Frame()
	releaseXY(tt, 240, 240)
	tt.Frame()
	cues(t, before)
	quiet(t, tt)
}

// 验连出一根新管道报一次成功，重复连同一根不再响第二声。
func TestCanvasLinkSounds(t *testing.T) {
	g := twoNodes()
	g.Reset(64)
	tt := ui.NewTester(func() {
		NodeEditor("画布", g, NodeEditorOptions{Height: 300})
	}, 400, 300)
	tt.Frame()
	before := baseline()
	// a's output socket sits at its right edge, b's input at the left one.
	pressXY(tt, 100, 20)
	tt.Frame()
	moveXY(tt, 300, 20)
	tt.Frame()
	releaseXY(tt, 300, 20)
	tt.Frame()
	if len(g.Edges) != 1 {
		t.Fatalf("the drag left %d edges, want 1", len(g.Edges))
	}
	cues(t, before, sound.Success)
	before = baseline()
	pressXY(tt, 100, 20)
	tt.Frame()
	moveXY(tt, 300, 20)
	tt.Frame()
	releaseXY(tt, 300, 20)
	tt.Frame()
	if len(g.Edges) != 1 {
		t.Fatalf("the repeat drag added an edge: %v", g.Edges)
	}
	cues(t, before)
	quiet(t, tt)
}
