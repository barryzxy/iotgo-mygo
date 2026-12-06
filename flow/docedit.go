package flow

import (
	"bytes"
	"encoding/json"
)

// DefaultHistory is how many states an editor remembers. A state is a screen
// as its own file, which is small next to what an archive keeps, but nobody
// means to step back a hundred times.
const DefaultHistory = 64

// ResetHistory starts a screen's undo stack, seeded with the screen as it
// stands. An app calls it on taking a screen onto its editing page, so
// the first undo returns to what was opened rather than to nothing.
//
// The name says which Reset it is: FlowGraph.Reset seeds a graph, and a Doc
// with its contents cleared is a different thing entirely.
func (d *Doc) ResetHistory(limit int) {
	d.hist = NewHistory[[]byte](limit)
	d.hist.Push(d.snapshot())
}

// Commit records the screen as it now stands, so the author can come back to
// it. Call it after a change, not before: a stack of states has no words
// for a change that never happened, and an app that snapshotted first had to
// take the snapshot back when it turned out the change was nothing.
//
// A screen with no stack yet gets one holding only this state, which is what
// an app that forgot to seed it still deserves.
func (d *Doc) Commit() {
	if d.hist == nil {
		d.ResetHistory(DefaultHistory)
		return
	}
	next := d.snapshot()
	if len(next) == 0 || bytes.Equal(d.hist.Current(), next) {
		return
	}
	d.hist.Push(next)
}

// CanUndo reports whether an earlier state of the screen is waiting.
func (d *Doc) CanUndo() bool { return d.hist != nil && d.hist.CanUndo() }

// CanRedo reports whether a state the author stepped back from is waiting.
func (d *Doc) CanRedo() bool { return d.hist != nil && d.hist.CanRedo() }

// Undo rolls the screen back one state and reports whether it did.
func (d *Doc) Undo() bool {
	if !d.CanUndo() {
		return false
	}
	state := d.hist.Undo()
	if !d.restore(state) {
		// The screen stayed where it was, so the stack must too, or the next
		// undo would step back from a state nobody is looking at.
		d.hist.Redo()
		return false
	}
	return true
}

// Redo reapplies one rolled-back state and reports whether it did.
func (d *Doc) Redo() bool {
	if !d.CanRedo() {
		return false
	}
	state := d.hist.Redo()
	if !d.restore(state) {
		d.hist.Undo()
		return false
	}
	return true
}

// snapshot is the screen as its own file, or nothing when it cannot be
// written. A screen that will not write has no states to remember, and the
// author finds that out when saving rather than from a half undo.
func (d *Doc) snapshot() []byte {
	b, err := d.JSON()
	if err != nil {
		return nil
	}
	return b
}

// restore puts a snapshot back onto the screen it came from, in the same
// document the app is holding. Validate is read past on purpose: a screen
// caught between two edits is often invalid, and stepping back through one is
// what an undo is for. The swap leaves the stack alone: it is the road
// rather than one of the states along it.
func (d *Doc) restore(b []byte) bool {
	var f docFile
	if err := json.Unmarshal(b, &f); err != nil || f.Doc == nil {
		return false
	}
	hist := d.hist
	*d = *f.Doc
	d.hist = hist
	return true
}
