package flow

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// editorWith builds a NodeEditor whose Controls layer carries the given
// panels, so each test drives a real overlay inside a live editor.
func editorWith(t *testing.T, g *FlowGraph, st **EditorState, controls func(*ui.Context, *EditorState)) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		NodeEditor(c, "画布", g, NodeEditorOptions{
			Height: 300,
			Controls: func(c *ui.Context, s *EditorState) {
				if *st == nil {
					*st = s
				}
				controls(c, s)
			},
		})
	}, 500, 300)
	return tt
}

// TestEditorControlsZoomAndUndo 验浮层按钮改的是同一份相机、撤销真的回滚。
func TestEditorControlsZoomAndUndo(t *testing.T) {
	g := twoNodes()
	g.Reset(64)
	g.AddNode(FlowNode{ID: "c", X: 40, Y: 260, In: true})
	g.Commit()
	var st *EditorState
	tt := editorWith(t, g, &st, func(c *ui.Context, s *EditorState) {
		EditorControls(c, s, EditorControlsOptions{Graph: g})
	})
	tt.Frame()
	before := st.Zoom()
	if _, ok := tt.Find("Zoom in"); !ok {
		t.Fatalf("no zoom button in %q", tt.Texts())
	} else {
		tt.Click("Zoom in")
	}
	tt.Frame()
	if st.Zoom() <= before {
		t.Errorf("zoom held at %v after +", st.Zoom())
	}
	tt.Press(20, 20)
	tt.Move(60, 60)
	tt.Release(60, 60)
	tt.Frame()
	if _, ok := tt.Find("Undo"); ok {
		tt.Click("Undo")
		tt.Frame()
		if len(g.Nodes) != 2 {
			t.Errorf("undo left %d nodes, want 2", len(g.Nodes))
		}
	} else {
		t.Error("no undo button despite a live history")
	}
}

// TestNodeSearchPicksNode 验过滤命中、点选居中、面板自动收起。
func TestNodeSearchPicksNode(t *testing.T) {
	g := twoNodes()
	show := true
	var st *EditorState
	before := baseline()
	tt := editorWith(t, g, &st, func(c *ui.Context, s *EditorState) {
		NodeSearch(c, s, NodeSearchOptions{Graph: g, Show: &show})
	})
	tt.Frame()
	if !tt.HasText("a") {
		t.Fatalf("palette listed %q", tt.Texts())
	}
	// Opening is chimed once, not on every frame the palette is rebuilt.
	cues(t, before, sound.Open)
	st.Search = "no-such-node"
	tt.Frame()
	if !tt.HasText("No matching nodes") {
		t.Errorf("filter kept rows for a bogus query: %q", tt.Texts())
	}
	st.Search = ""
	tt.Frame()
	before = baseline()
	if _, ok := tt.Find("id · b"); ok {
		tt.Click("id · b")
		tt.Frame()
	} else {
		t.Fatalf("row for b missing: %q", tt.Texts())
	}
	if show {
		t.Error("picking a row did not close the palette")
	}
	// The pick sounds, and so does the palette folding back out of the way.
	cues(t, before, sound.Select, sound.Close)
	if st.Selected() != "b" {
		t.Errorf("selection is %q, want b", st.Selected())
	}
	if len(st.Log) == 0 || st.Log[len(st.Log)-1].Kind != "select" {
		t.Errorf("pick logged %v", st.Log)
	}
}

// TestZoomSelectPinsLevel 验档位写进相机并收起弹层。
func TestZoomSelectPinsLevel(t *testing.T) {
	g := twoNodes()
	open := true
	var st *EditorState
	tt := editorWith(t, g, &st, func(c *ui.Context, s *EditorState) {
		ZoomSelect(c, s, ZoomSelectOptions{Graph: g, Open: &open})
	})
	tt.Frame()
	before := baseline()
	if _, ok := tt.Find("150%"); ok {
		tt.Click("150%")
		tt.Frame()
	} else {
		t.Fatalf("no level rows in %q", tt.Texts())
	}
	if st.Zoom() != 1.5 {
		t.Errorf("zoom is %v, want 1.5", st.Zoom())
	}
	if open {
		t.Error("popup stayed open after a pick")
	}
	// A pinned level is a choice, so it says so once.
	cues(t, before, sound.Select)
}

// TestDevToolsPanelReportsState 验面板回显视口与选中、× 关闭。
func TestDevToolsPanelReportsState(t *testing.T) {
	g := twoNodes()
	show := true
	var st *EditorState
	before := baseline()
	tt := editorWith(t, g, &st, func(c *ui.Context, s *EditorState) {
		DevToolsPanel(c, s, DevToolsPanelOptions{Graph: g, Show: &show})
	})
	tt.Frame()
	if !tt.HasText("FLOW DEVTOOLS") || !tt.HasText("2 nodes  0 edges") {
		t.Fatalf("panel text %q", tt.Texts())
	}
	// The inspector chimes once as it comes up, not on each rebuilt frame.
	cues(t, before, sound.Open)
	tt.Press(50, 20)
	tt.Move(70, 30)
	tt.Release(70, 30)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("selected: a") {
		t.Errorf("selection line missing after press: %q", tt.Texts())
	}
	before = baseline()
	if _, ok := tt.Find("×"); ok {
		tt.Click("×")
		tt.Frame()
	}
	if show {
		t.Error("close button did not fold the panel")
	}
	cues(t, before, sound.Close)
}

// TestNodeToolbarSurvivesCamera 验锚点随选中出现、相机移动后仍无跨帧句柄 panic。
func TestNodeToolbarSurvivesCamera(t *testing.T) {
	g := twoNodes()
	var st *EditorState
	tt := editorWith(t, g, &st, func(c *ui.Context, s *EditorState) {
		NodeToolbar(c, s, NodeToolbarOptions{Graph: g}, func() {
			ui.Box(c).Size(60, 20).Label("tools")
		})
	})
	tt.Frame()
	if tt.HasText("tools") {
		t.Error("toolbar showed with nothing selected")
	}
	tt.Press(50, 20)
	tt.Move(52, 22)
	tt.Release(52, 22)
	tt.Frame()
	if !tt.HasText("tools") {
		t.Fatalf("toolbar missing after selecting: %q", tt.Texts())
	}
	tt.Press(400, 250)
	tt.Move(360, 220)
	tt.Release(360, 220)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
}
