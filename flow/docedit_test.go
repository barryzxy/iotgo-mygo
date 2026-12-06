package flow

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// boardDoc is a whole, valid screen with a node whose title a test can change
// and a link whose far end a test can drop off the screen.
func boardDoc() *Doc {
	return New("Board", 640, 200).
		Node("amp", ShapeRect).At(10, 10, 180, 180).Title("Driver").
		Node("ant", ShapeRect).At(220, 10, 180, 180).Title("Antenna").
		Link("amp", SideRight, "ant", SideLeft).
		MustDoc()
}

// Rolling a screen back puts it as it was into the document the app is
// holding, so nothing beside the canvas has to be re-pointed after an undo.
func TestDocUndoKeepsTheHeldScreen(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "Renamed"
	doc.Commit()
	if !doc.CanUndo() {
		t.Fatal("a committed change left nothing to step back from")
	}
	held := doc
	if !doc.Undo() {
		t.Fatal("undo refused a state that was waiting")
	}
	if doc != held {
		t.Fatal("undo handed back a different document")
	}
	if got := doc.Nodes[0].Title; got != "Driver" {
		t.Errorf("the rolled-back screen is titled %q", got)
	}
	if !doc.CanRedo() {
		t.Error("stepping back left nothing to step forward to")
	}
}

// Committing a screen that did not change records nothing, so an editor may
// commit after every handler instead of working out first whether anything
// actually moved.
func TestDocCommitSkipsWhatDidNotChange(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.Commit()
	if doc.CanUndo() {
		t.Fatal("an unchanged screen was given a state to roll back to")
	}
	doc.NodeByID("amp").Hidden = true
	doc.Commit()
	if !doc.CanUndo() {
		t.Fatal("a real change went unremembered")
	}
}

// A screen caught between two edits rolls back all the same: an undo that
// insisted on a valid screen would strand its author on the half-finished one
// they were trying to leave.
func TestDocUndoStepsThroughAnUnfinishedScreen(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.Links[0].To = Port{Node: "gone", Side: SideLeft}
	doc.Commit()
	if err := doc.Validate(); err == nil {
		t.Fatal("the broken screen still reads as valid, so this proves nothing")
	}
	if !doc.Undo() {
		t.Fatal("undo refused the screen because it was not valid")
	}
	if err := doc.Validate(); err != nil {
		t.Errorf("rolling back left a screen nobody had made: %v", err)
	}
}

// Stepping back does not end the history: the states before it are still
// there to step back through, and forward again over.
func TestDocUndoRollsFurtherBackThanOnce(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "First"
	doc.Commit()
	doc.NodeByID("amp").Title = "Second"
	doc.Commit()
	if !doc.Undo() {
		t.Fatal("the second state would not roll back")
	}
	if got := doc.Nodes[0].Title; got != "First" {
		t.Fatalf("one step back landed on %q", got)
	}
	if !doc.Undo() {
		t.Fatal("the stack gave up after a single roll")
	}
	if got := doc.Nodes[0].Title; got != "Driver" {
		t.Errorf("two steps back landed on %q", got)
	}
	if doc.CanUndo() {
		t.Error("the screen that was opened is rollable past")
	}
	if !doc.Redo() {
		t.Fatal("undoing twice left nothing to redo")
	}
	if got := doc.Nodes[0].Title; got != "First" {
		t.Errorf("redo went to %q", got)
	}
}

// The squares the screen floats over its canvas undo and redo the document,
// and tell the app it was done, so a panel beside it stops describing a
// change nobody is looking at any more.
func TestDiagramHistoryControlsRollTheScreen(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "Renamed"
	doc.Commit()
	told := 0
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{
			Doc:     doc,
			Options: ViewOptions{EnableHistory: true},
			Change:  func() { told++ },
		})
	}, 400, 200)
	tt.Frame()
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("the screen has no undo square: %v", err)
	}
	tt.Frame()
	if got := doc.Nodes[0].Title; got != "Driver" {
		t.Errorf("the square left the screen titled %q", got)
	}
	if err := tt.Click("Redo"); err != nil {
		t.Fatalf("the screen has no redo square: %v", err)
	}
	tt.Frame()
	if got := doc.Nodes[0].Title; got != "Renamed" {
		t.Errorf("redo left the screen titled %q", got)
	}
	if told != 2 {
		t.Errorf("the app was told %d times about two rolls", told)
	}
}

// A wall screen is not being laid out, so it offers no undo: an operator
// who presses for one should find nothing rather than a change taken out
// from under the person beside them.
func TestDiagramWallScreenOffersNoUndo(t *testing.T) {
	doc := boardDoc()
	doc.ResetHistory(8)
	doc.NodeByID("amp").Title = "Renamed"
	doc.Commit()
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{Doc: doc, Options: ViewOptions{EnableZoom: true, ShowFitButton: true}})
	}, 400, 200)
	tt.Frame()
	if _, ok := tt.Find("Undo"); ok {
		t.Error("the wall screen grew an undo square")
	}
	if _, ok := tt.Find("Zoom in"); !ok {
		t.Error("the wall screen lost the zoom it was asked for")
	}
}
