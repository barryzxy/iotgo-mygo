package flow

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Editor sizes, in DIPs, kept from drifting into the options.
const (
	edNodeW    = 140.0
	edNodeH    = 48.0
	edPortR    = 6.0
	edGrabR    = 12.0
	edMapW     = 128.0
	edMapH     = 96.0
	edMinZoom  = 0.2
	edMaxZoom  = 4.0
	edEdgeStep = 16
)

// NodeEditorOptions tune a NodeEditor.
type NodeEditorOptions struct {
	// Height caps the view; zero lets it fill the parent.
	Height float32
	// EdgeKind routes the links; straight by default.
	EdgeKind EdgeKind
	// Background is the canvas color; zero uses the surface.
	Background s.Color
	// Grid paints a lattice under the nodes; GridNone leaves it plain.
	Grid GridKind
	// Change runs on the UI thread after an edit lands.
	Change func()
	// Controls builds floating panels over the canvas, as React Flow's
	// Panel does; they share the editor state through st.
	Controls func(c *ui.Context, st *EditorState)
}

// editState keeps camera and gesture between frames; EditorState is the
// handle the floating controls share with the canvas.
type EditorState = editState

// NodeEditor draws g on a pan-zoom canvas you can edit.
func NodeEditor(label string, g *FlowGraph, o NodeEditorOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("diagram: NodeEditor needs a label")
	}
	if g == nil {
		panic("diagram: NodeEditor needs a graph")
	}
	t := c.Theme()
	if o.Background.A == 0 {
		o.Background = s.Palette.Surface
	}
	if g.hist == nil {
		g.Reset(DefaultHistory)
	}
	root := ui.Column().Style(s.Width(s.Fill))
	if o.Height > 0 {
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Height(o.Height))
	} else {
		// TODO(mygo 1.0): .Fill is an attribute now: put s.Fill(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .Background(o.Background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(o.Background)).Role(ui.RoleImage).Label(label).Focusable()
		st := keepEditState(canvas)
		// 输入回调里绝不能用捕获的 canvas 句柄（SetChanged/Shortcut 会跨帧
		// 取节点而 panic）：改 st 后 return true，deliver 会自动请求新帧重绘。
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		canvas.HandleInput(func(ev ui.InputEvent) bool { return navigate(st, g, o, ev) })
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		canvas.Style(s.Cursor(cursorOf(st)))
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			st.vw, st.vh = float64(r.W), float64(r.H)
			paint(p, view{cam: st.cam, r: r, t: *t, col: theme.Palette(), kind: o.EdgeKind, grid: o.Grid}, g, st)
		})
		if o.Controls != nil {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true).Children(func() {
				o.Controls(st)
			})
		}
	})
}

// navigate edits the graph from raw input events.
func navigate(st *editState, g *FlowGraph, o NodeEditorOptions, ev ui.InputEvent) bool {
	world := st.cam.ToWorld(Pt{X: float64(ev.X), Y: float64(ev.Y)})
	// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
	switch ev.Kind {
	case ui.InputPointerDown:
		return press(st, g, world, Pt{X: float64(ev.X), Y: float64(ev.Y)}, ev.Button, ev.Mods&ui.Shift != 0)
	case ui.InputPointerMove:
		move(st, g, world, Pt{X: float64(ev.X), Y: float64(ev.Y)})
		return true
	case ui.InputPointerUp:
		release(st, g, o, world)
		return true
	case ui.InputScroll:
		st.cam.Pan.X -= float64(ev.DX)
		st.cam.Pan.Y -= float64(ev.DY)
		return true
	case ui.InputZoom:
		st.cam = clampZoom(st.cam.ZoomAt(float64(ev.Scale), Pt{X: float64(ev.X), Y: float64(ev.Y)}))
		return true
	}
	if undoRedo(st, g, o, ev) {
		return true
	}
	return editKeys(st, g, o, ev)
}

// editKeys deletes or duplicates the whole selection from a plain key, since
// the canvas cannot own a button for it the way the Inspector can.
func editKeys(st *editState, g *FlowGraph, o NodeEditorOptions, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown {
		return false
	}
	sel := st.SelectedNodes()
	switch ev.Key {
	case ui.KeyDelete, ui.KeyBackspace:
		if n := g.RemoveNodes(sel); n > 0 {
			st.ClearSelection()
			st.note("delete", "", "removed selected nodes")
			changed(o)
			return true
		}
	case ui.KeyD:
		if ev.Mods&ui.Cmd != 0 && len(sel) > 0 {
			if ids := g.DuplicateNodes(sel, 24, 24); len(ids) > 0 {
				st.note("duplicate", ids[0], "cloned selection")
				changed(o)
				return true
			}
		}
	}
	return false
}

// undoRedo rolls the graph on a control-Z or control-shift-Z read straight
// off the key event, since the handler can't touch the canvas handle.
func undoRedo(st *editState, g *FlowGraph, o NodeEditorOptions, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown || ev.Mods&ui.Cmd == 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyZ:
		if ev.Mods&ui.Shift != 0 {
			if g.Redo() {
				st.note("redo", "", "restored one edit")
				changed(o)
				return true
			}
			return false
		}
		if g.Undo() {
			st.note("undo", "", "rolled one edit back")
			changed(o)
			return true
		}
	case ui.KeyY:
		if g.Redo() {
			st.note("redo", "", "restored one edit")
			changed(o)
			return true
		}
	}
	return false
}

// changed tells the host an edit landed; the returned true repaints the canvas.
func changed(o NodeEditorOptions) {
	if o.Change != nil {
		o.Change()
	}
}

// clampZoom keeps the camera inside its scale band.
func clampZoom(c Camera) Camera {
	if c.Zoom < edMinZoom {
		c.Zoom = edMinZoom
	}
	if c.Zoom > edMaxZoom {
		c.Zoom = edMaxZoom
	}
	return c
}

// cursorOf picks a pointer shape for the current gesture.
func cursorOf(st *editState) s.CursorShape {
	switch {
	case st.panning || st.drag >= 0:
		return s.CursorGrabbing
	case st.link >= 0:
		return s.CursorCrosshair
	default:
		return s.CursorGrab
	}
}
