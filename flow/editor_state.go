package flow

import (
	"github.com/egoist/mygo/ui"
)

// editState keeps camera and gesture between frames. The exported half is
// what the floating controls read and write; the private half belongs to
// the pointer gestures inside NodeEditor alone.
type editState struct {
	cam      Camera
	sel      string
	also     []string
	drag     int
	link     int
	linkPort int
	panning  bool
	moved    bool
	last     Pt
	origin   Pt

	// Search holds the NodeSearch query text as a signal, which is what the
	// field writes and the list of matches follows.
	Search *ui.Signal[string]
	// edits counts the changes the canvas and the panels are built under: a
	// 1.0 view runs once, so a move of the camera says so here.
	edits *ui.Signal[int]
	// Log records recent edits for DevToolsPanel, newest last.
	Log []EditorChange
	// vw, vh cache the canvas viewport measured during Draw.
	vw, vh float64
	// searchUp and devUp remember whether a floating panel was last up. The
	// panels are built again with every edit, so the sound of one folding
	// away cannot be remembered by the panel itself.
	searchUp bool
	devUp    bool
}

// changed says the editor moved of its own accord, which is what builds the
// canvas and the panels over it again.
func (st *editState) changed() {
	st.edits.Set(st.edits.Peek() + 1)
}

// following is the count the editor's parts read as they are built, so that
// what they show is what the last edit left.
func (st *editState) following() int { return st.edits.Get() }

// EditorChange is one entry in the editor's change log.
type EditorChange struct {
	// Kind is the action: "add", "link", "move", "undo"...
	Kind string
	// Target names the node or edge the action touched.
	Target string
	// Detail carries a short human-readable tail.
	Detail string
}

// Zoom reports the current camera scale.
func (s *editState) Zoom() float64 { return s.cam.Zoom }

// Pan reports the current screen-space pan.
func (s *editState) Pan() (x, y float64) { return s.cam.Pan.X, s.cam.Pan.Y }

// Selected is the node id the editor highlights, or "".
func (s *editState) Selected() string { return s.sel }

// SelectedNodes lists the whole selection, primary first. A single click
// leaves it one long; shift-clicks grow it.
func (s *editState) SelectedNodes() []string {
	if s.sel == "" {
		return append([]string(nil), s.also...)
	}
	return append([]string{s.sel}, s.also...)
}

// isSelected reports whether id is primary or an added member of the set.
func (s *editState) isSelected(id string) bool {
	if id == "" || id == s.sel {
		return id != ""
	}
	for _, x := range s.also {
		if x == id {
			return true
		}
	}
	return false
}

// SelectNode makes id the selection, or toggles its membership when additive.
// The primary slot stays populated so the toolbar keeps one anchor to hang on.
func (s *editState) SelectNode(g *FlowGraph, id string, additive bool) {
	if id == "" {
		return
	}
	if !additive {
		s.sel, s.also = id, nil
		s.center(g, id)
		return
	}
	if s.sel == "" {
		s.sel = id
		return
	}
	if s.sel == id {
		if len(s.also) > 0 {
			s.sel, s.also = s.also[0], s.also[1:]
		} else {
			s.sel = ""
		}
		return
	}
	for i, x := range s.also {
		if x == id {
			s.also = append(s.also[:i], s.also[i+1:]...)
			return
		}
	}
	s.also = append(s.also, id)
}

// ClearSelection empties the whole set.
func (s *editState) ClearSelection() { s.sel, s.also = "", nil }

// zoomBy rescales around the cached viewport center and keeps the band.
func (s *editState) zoomBy(factor float64) {
	s.cam = clampZoom(s.cam.ZoomAt(factor, Pt{X: s.vw / 2, Y: s.vh / 2}))
}

// setZoom rescales to an exact level around the viewport center.
func (s *editState) setZoom(want float64) {
	s.cam = clampZoom(s.cam.ZoomTo(want, s.vw, s.vh))
}

// pick selects a node for the editor and recenters it, as search does.
func (s *editState) pick(g *FlowGraph, id string) {
	s.sel, s.also = id, nil
	s.center(g, id)
	s.note("select", id, "focused from panel")
}

// fit frames the whole graph inside the viewport with slack.
func (s *editState) fit(g *FlowGraph) {
	if len(g.Nodes) == 0 || s.vw <= 0 {
		return
	}
	lo, hi := bbox(g)
	s.cam = clampZoom(s.cam.Fit(lo, hi, s.vw, s.vh, 24))
}

// center pans so the node sits at the viewport center.
func (s *editState) center(g *FlowGraph, id string) {
	i := g.nodeIndex(id)
	if i < 0 || s.vw <= 0 {
		return
	}
	n := g.Nodes[i]
	s.cam = s.cam.CenterOn(Pt{X: n.X + n.W/2, Y: n.Y + n.H/2}, s.vw, s.vh)
}

// note appends a change log entry, keeping the last 64 like a scrollback.
func (s *editState) note(kind, target, detail string) {
	s.Log = append(s.Log, EditorChange{Kind: kind, Target: target, Detail: detail})
	if len(s.Log) > 64 {
		s.Log = s.Log[len(s.Log)-64:]
	}
}

// newEditState is the camera and the gestures of one editor, made as the
// editor is made: a 1.0 component holds its own state, which lasts as long as
// the element does, and the floating panels built beside the canvas share it.
func newEditState() *editState {
	return &editState{
		cam:      Default(),
		drag:     -1,
		link:     -1,
		linkPort: -1,
		Search:   ui.NewSignal(""),
		edits:    ui.NewSignal[int](0),
	}
}
