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
	Controls func(st *EditorState)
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
	// The state is the editor's own, made once as the editor is: what the
	// gestures and the panels write is followed through st.edits.
	st := newEditState()
	root.Children(func() {
		// The canvas stands for as long as the editor does, and is painted
		// again as it moves: an element made anew on every edit loses the
		// pointer's hold, so a node slips out from under the drag and a
		// link is never drawn to its end.
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(o.Background), s.Cursor(func() s.CursorShape { return cursorOf(st) })).Role(ui.RoleImage).Label(label).Focusable()
		// The canvas answers for its own gestures: what a press took hold of
		// decides whether the moves pan the board or drag a node.
		canvas = canvas.
			OnPointer(func(ev ui.PointerEvent) { drag(st, g, o, ev) }).
			OnScroll(func(ev ui.ScrollEvent) bool { return wheel(st, ev) }).
			OnPinch(func(p ui.Pinch) { pinch(st, p) }).
			OnKey(func(k ui.KeyEvent) bool { return navigateKeys(st, g, o, k) })
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			st.vw, st.vh = float64(r.W), float64(r.H)
			paint(p, view{cam: st.cam, r: r, t: *t, col: theme.Palette(), kind: o.EdgeKind, grid: o.Grid}, g, st)
		})
		// An edit is followed by asking the canvas to paint again, which is
		// what shows the camera, the selection and the graph as they are.
		ui.Effect(func() {
			st.edits.Get()
			canvas.Repaint()
		})
		if o.Controls != nil {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true).Children(func() {
				// The panels are made again edit for edit: none of them
				// holds the pointer across a gesture.
				ui.Dynamic(func() {
					st.following()
					o.Controls(st)
				})
			})
		}
	})
	return root
}

// drag is the canvas holding the pointer: where a press took hold decides
// whether the moves pan the board or drag a node, and what a release means.
func drag(st *editState, g *FlowGraph, o NodeEditorOptions, ev ui.PointerEvent) {
	world := st.cam.ToWorld(Pt{X: float64(ev.X), Y: float64(ev.Y)})
	at := Pt{X: float64(ev.X), Y: float64(ev.Y)}
	switch ev.Kind {
	case ui.PointerPress:
		press(st, g, world, at, ev.Button, ev.Mods&ui.Shift != 0)
	case ui.PointerMove:
		move(st, g, world, at)
	case ui.PointerRelease, ui.PointerCancel:
		release(st, g, o, world)
	default:
		return
	}
	st.changed()
}

// wheel pans the board by however far the wheel or the trackpad went, which
// is the canvas's own business rather than a scroll container's.
func wheel(st *editState, ev ui.ScrollEvent) bool {
	st.cam.Pan.X -= float64(ev.DX)
	st.cam.Pan.Y -= float64(ev.DY)
	st.changed()
	return true
}

// pinch scales the board about where the fingers are.
func pinch(st *editState, p ui.Pinch) {
	st.cam = clampZoom(st.cam.ZoomAt(float64(p.Scale), Pt{X: float64(p.X), Y: float64(p.Y)}))
	st.changed()
}

// navigateKeys edits the graph from a key: what the canvas cannot own a
// button for, the way the Inspector can.
func navigateKeys(st *editState, g *FlowGraph, o NodeEditorOptions, k ui.KeyEvent) bool {
	return undoRedo(st, g, o, k) || editKeys(st, g, o, k)
}

// editKeys deletes or duplicates the whole selection from a plain key.
func editKeys(st *editState, g *FlowGraph, o NodeEditorOptions, k ui.KeyEvent) bool {
	sel := st.SelectedNodes()
	switch k.Key {
	case ui.KeyDelete, ui.KeyBackspace:
		if n := g.RemoveNodes(sel); n > 0 {
			st.ClearSelection()
			st.note("delete", "", "removed selected nodes")
			changed(o)
			st.changed()
			return true
		}
	case ui.KeyD:
		if k.Mods&ui.Cmd != 0 && len(sel) > 0 {
			if ids := g.DuplicateNodes(sel, 24, 24); len(ids) > 0 {
				st.note("duplicate", ids[0], "cloned selection")
				changed(o)
				st.changed()
				return true
			}
		}
	}
	return false
}

// undoRedo rolls the graph on a control-Z or control-shift-Z read straight
// off the key event, since the handler can't touch the canvas handle.
func undoRedo(st *editState, g *FlowGraph, o NodeEditorOptions, k ui.KeyEvent) bool {
	if k.Mods&ui.Cmd == 0 {
		return false
	}
	switch k.Key {
	case ui.KeyZ:
		if k.Mods&ui.Shift != 0 {
			if g.Redo() {
				st.note("redo", "", "restored one edit")
				changed(o)
				st.changed()
				return true
			}
			return false
		}
		if g.Undo() {
			st.note("undo", "", "rolled one edit back")
			changed(o)
			st.changed()
			return true
		}
	case ui.KeyY:
		if g.Redo() {
			st.note("redo", "", "restored one edit")
			changed(o)
			st.changed()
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
