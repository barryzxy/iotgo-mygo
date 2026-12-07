package flow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NodeToolbarOptions anchors a host-built card over the selected node.
type NodeToolbarOptions struct {
	// Graph locates the node the editor currently selects.
	Graph *FlowGraph
	// Gap is the DIPs between node top and toolbar bottom edge.
	Gap float32
}

// NodeToolbar floats content above the selected node, like React Flow's
// NodeToolbar, by insetting a pass-through layer to the node's screen box.
//
// The toolbar rides the camera because every control edit invalidates and
// the whole editor subtree rebuilds in that frame, recomputing the anchor.
func NodeToolbar(st *EditorState, o NodeToolbarOptions, content func()) (root ui.Element) {
	c := ui.Current()
	t := c.Theme()
	gap := o.Gap
	if gap == 0 {
		gap = float32(t.Space(1.5))
	}
	root = ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
	root.Children(func() {
		x, y, _, ok := toolbarAnchor(st, o.Graph)
		if !ok {
			return
		}
		// Anchor at the node's top-left and lift by the gap; the card is
		// host content, so its own height and look stay the host's call.
		// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y)).Style(s.Translate(0, -gap)).Children(content)
	})
	return root
}

// toolbarAnchor maps the selected node's top-left into canvas coordinates.
func toolbarAnchor(st *editState, g *FlowGraph) (x, y, w float32, ok bool) {
	if g == nil || st.sel == "" {
		return 0, 0, 0, false
	}
	i := g.nodeIndex(st.sel)
	if i < 0 {
		return 0, 0, 0, false
	}
	n := g.Nodes[i]
	if n.W == 0 {
		n.W = edNodeW
	}
	a := st.cam.ToScreen(Pt{X: n.X, Y: n.Y})
	return float32(a.X), float32(a.Y), float32(n.W * st.cam.Zoom), true
}
