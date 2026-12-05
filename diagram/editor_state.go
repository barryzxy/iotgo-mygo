package diagram

import (
	fl "github.com/barryzxy/iotgo-mygo/flow"
	"github.com/egoist/mygo/ui"
)

// editState keeps camera and gesture between frames. The exported half is
// what the floating controls read and write; the private half belongs to
// the pointer gestures inside NodeEditor alone.
type editState struct {
	cam     fl.Camera
	sel     string
	drag    int
	link    int
	panning bool
	moved   bool
	last    fl.Pt
	origin  fl.Pt

	// Search holds the NodeSearch query text, kept here so the palette
	// shares one state pointer with the editor instead of a second Local.
	Search string
	// searchWas latches the palette's open edge to chime only once.
	searchWas bool
	// Log records recent edits for DevToolsPanel, newest last.
	Log []EditorChange
	// vw, vh cache the canvas viewport measured during Draw.
	vw, vh float64
}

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

// zoomBy rescales around the cached viewport center and keeps the band.
func (s *editState) zoomBy(factor float64) {
	s.cam = clampZoom(s.cam.ZoomAt(factor, fl.Pt{X: s.vw / 2, Y: s.vh / 2}))
}

// setZoom rescales to an exact level around the viewport center.
func (s *editState) setZoom(want float64) {
	s.cam = clampZoom(s.cam.ZoomTo(want, s.vw, s.vh))
}

// pick selects a node for the editor and recenters it, as search does.
func (s *editState) pick(g *FlowGraph, id string) {
	s.sel = id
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
	s.cam = s.cam.CenterOn(fl.Pt{X: n.X + n.W/2, Y: n.Y + n.H/2}, s.vw, s.vh)
}

// note appends a change log entry, keeping the last 64 like a scrollback.
func (s *editState) note(kind, target, detail string) {
	s.Log = append(s.Log, EditorChange{Kind: kind, Target: target, Detail: detail})
	if len(s.Log) > 64 {
		s.Log = s.Log[len(s.Log)-64:]
	}
}

// keepEditState returns the editor state hanging off host, for controls
// that build as siblings of the canvas and must not seed a second copy.
func keepEditState(host ui.Element) *editState {
	return ui.Local(host, "iotgo.nodeeditor.state", func() editState {
		return editState{cam: fl.Default(), drag: -1, link: -1}
	})
}
