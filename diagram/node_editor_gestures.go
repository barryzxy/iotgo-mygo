package diagram

import (
	fl "github.com/barryzxy/iotgo-mygo/flow"
)

// press begins a drag, a port link, or a pan.
func press(st *editState, g *FlowGraph, world, screen fl.Pt, button int) bool {
	if button != 0 {
		return false
	}
	grab := edGrabR / st.cam.Zoom
	if i, out := g.hitPort(world, grab); i >= 0 && out {
		st.link, st.last, st.moved = i, world, false
		return true
	}
	if i := g.hit(world); i >= 0 {
		st.sel, st.drag, st.moved = g.Nodes[i].ID, i, false
		st.origin = fl.Pt{X: world.X - g.Nodes[i].X, Y: world.Y - g.Nodes[i].Y}
		return true
	}
	st.panning, st.last, st.sel = true, screen, ""
	return true
}

// move follows the pointer for the gesture in flight.
func move(st *editState, g *FlowGraph, world, screen fl.Pt) {
	switch {
	case st.drag >= 0:
		n := &g.Nodes[st.drag]
		n.X, n.Y = world.X-st.origin.X, world.Y-st.origin.Y
		st.moved = true
	case st.link >= 0:
		st.last, st.moved = world, true
	case st.panning:
		st.cam.Pan.X += screen.X - st.last.X
		st.cam.Pan.Y += screen.Y - st.last.Y
		st.last = screen
	}
}

// release ends the gesture and commits any edit.
func release(st *editState, g *FlowGraph, o NodeEditorOptions, world fl.Pt) {
	switch {
	case st.drag >= 0:
		if st.moved {
			g.Commit()
			st.note("move", g.Nodes[st.drag].ID, "dropped at new spot")
			changed(o)
		}
	case st.link >= 0:
		if dst := g.hit(world); dst >= 0 && dst != st.link && g.Nodes[dst].In {
			if g.Link(g.Nodes[st.link].ID, g.Nodes[dst].ID) {
				g.Commit()
				st.note("link", g.Nodes[st.link].ID+"\u2192"+g.Nodes[dst].ID, "edge added")
				changed(o)
			}
		}
	}
	st.drag, st.link, st.panning, st.moved = -1, -1, false, false
}
