package diagram

import (
	fl "github.com/barryzxy/iotgo-mygo/flow"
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
	EdgeKind fl.EdgeKind
	// Background is the canvas color; zero uses the surface.
	Background ui.Color
	// Change runs on the UI thread after an edit lands.
	Change func()
}

// editState keeps camera and gesture between frames.
type editState struct {
	cam     fl.Camera
	sel     string
	drag    int
	link    int
	panning bool
	moved   bool
	last    fl.Pt
	origin  fl.Pt
}

// NodeEditor draws g on a pan-zoom canvas you can edit.
func NodeEditor(c *ui.Context, label string, g *FlowGraph, o NodeEditorOptions) ui.Element {
	if label == "" {
		panic("diagram: NodeEditor needs a label")
	}
	if g == nil {
		panic("diagram: NodeEditor needs a graph")
	}
	t := c.Theme()
	if o.Background.A == 0 {
		o.Background = t.Surface
	}
	if g.hist == nil {
		g.Reset(64)
	}
	root := ui.Column(c).FillWidth()
	if o.Height > 0 {
		root.Height(o.Height)
	} else {
		root.Fill()
	}
	return root.Children(func() {
		canvas := ui.Box(c).Fill().Clip().Role(ui.RoleImage).Label(label).Focusable().Background(o.Background)
		st := ui.Local(canvas, "iotgo.nodeeditor", func() editState {
			return editState{cam: fl.Default(), drag: -1, link: -1}
		})
		canvas.HandleInput(func(ev ui.InputEvent) bool { return navigate(canvas, st, g, o, ev) })
		canvas.Cursor(cursorOf(st))
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			paint(p, view{cam: st.cam, r: r, t: *t, kind: o.EdgeKind}, g, st)
		})
	})
}

// navigate edits the graph from raw input events.
func navigate(canvas ui.Element, st *editState, g *FlowGraph, o NodeEditorOptions, ev ui.InputEvent) bool {
	world := st.cam.ToWorld(fl.Pt{X: float64(ev.X), Y: float64(ev.Y)})
	switch ev.Kind {
	case ui.InputPointerDown:
		return press(canvas, st, g, world, fl.Pt{X: float64(ev.X), Y: float64(ev.Y)}, ev.Button)
	case ui.InputPointerMove:
		move(st, g, world, fl.Pt{X: float64(ev.X), Y: float64(ev.Y)})
		canvas.SetChanged()
		return true
	case ui.InputPointerUp:
		release(canvas, st, g, o, world)
		return true
	case ui.InputScroll:
		st.cam.Pan.X -= float64(ev.DX)
		st.cam.Pan.Y -= float64(ev.DY)
		canvas.SetChanged()
		return true
	case ui.InputZoom:
		st.cam = clampZoom(st.cam.ZoomAt(float64(ev.Scale), fl.Pt{X: float64(ev.X), Y: float64(ev.Y)}))
		canvas.SetChanged()
		return true
	}
	return undoRedo(canvas, g, o)
}

// undoRedo rolls the graph on a control-Z or control-shift-Z.
func undoRedo(canvas ui.Element, g *FlowGraph, o NodeEditorOptions) bool {
	if canvas.Shortcut(ui.Cmd, ui.KeyZ) && g.Undo() {
		changed(canvas, o)
		return true
	}
	redo := canvas.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ) || canvas.Shortcut(ui.Cmd, ui.KeyY)
	if redo && g.Redo() {
		changed(canvas, o)
		return true
	}
	return false
}

// changed repaints and tells the host an edit landed.
func changed(canvas ui.Element, o NodeEditorOptions) {
	canvas.SetChanged()
	if o.Change != nil {
		o.Change()
	}
}

// clampZoom keeps the camera inside its scale band.
func clampZoom(c fl.Camera) fl.Camera {
	if c.Zoom < edMinZoom {
		c.Zoom = edMinZoom
	}
	if c.Zoom > edMaxZoom {
		c.Zoom = edMaxZoom
	}
	return c
}

// cursorOf picks a pointer shape for the current gesture.
func cursorOf(st *editState) ui.Cursor {
	switch {
	case st.panning || st.drag >= 0:
		return ui.CursorGrabbing
	case st.link >= 0:
		return ui.CursorCrosshair
	default:
		return ui.CursorGrab
	}
}
