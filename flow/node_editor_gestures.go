package flow

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/sound"
)

// press begins a drag, a port link, or a pan. additive extends the selection
// set instead of replacing it, matching shift-click on a node.
func press(st *editState, g *FlowGraph, world, screen Pt, button int, additive bool) bool {
	if button != 0 {
		return false
	}
	grab := edGrabR / st.cam.Zoom
	if i, pn, out := g.hitPort(world, grab); i >= 0 && out {
		st.link, st.linkPort, st.last, st.moved = i, pn, world, false
		return true
	}
	if i := g.hit(world); i >= 0 {
		before := st.SelectedNodes()
		st.SelectNode(g, g.Nodes[i].ID, additive)
		// The canvas paints nodes, it has no button to sound the pick, so the
		// changed set says it.
		if !slices.Equal(before, st.SelectedNodes()) {
			sound.Play(sound.Select)
		}
		st.drag, st.moved = i, false
		st.origin = Pt{X: world.X - g.Nodes[i].X, Y: world.Y - g.Nodes[i].Y}
		return true
	}
	st.panning, st.last = true, screen
	if !additive {
		st.ClearSelection()
	}
	return true
}

// move follows the pointer for the gesture in flight.
func move(st *editState, g *FlowGraph, world, screen Pt) {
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
func release(st *editState, g *FlowGraph, o NodeEditorOptions, world Pt) {
	switch {
	case st.drag >= 0:
		if st.moved {
			g.Commit()
			st.note("move", g.Nodes[st.drag].ID, "dropped at new spot")
			// Only a node that really left its spot lands with a sound.
			sound.Play(sound.Drop)
			changed(o)
		}
	case st.link >= 0:
		dn, dp, _ := g.hitPort(world, edGrabR/st.cam.Zoom)
		if dn < 0 {
			dn, dp = g.hit(world), -1
		}
		if dn >= 0 && dn != st.link && g.hasInput(dn) {
			src := g.portID(st.link, st.linkPort)
			dst := g.portID(dn, dp)
			if g.LinkPorts(g.Nodes[st.link].ID, src, g.Nodes[dn].ID, dst) {
				g.Commit()
				st.note("link", g.Nodes[st.link].ID+"\u2192"+g.Nodes[dn].ID, "edge added")
				sound.Play(sound.Success)
				changed(o)
			}
		}
	}
	st.drag, st.link, st.linkPort, st.panning, st.moved = -1, -1, -1, false, false
}
