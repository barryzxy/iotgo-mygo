package overlay

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestAlertDialog(t *testing.T) {
	open, chosen, changed := true, -1, 0
	tt := ui.NewTester(func(c *ui.Context) {
		root := AlertDialog(c, "Keep this work?", "It is lost if you don't save.",
			&open, AlertDialogOptions{Buttons: []string{"Discard", "Save"},
				OnChosen: func(i int) { chosen = i }})
		if root.Changed() {
			changed++
		}
	}, 600, 400)
	before := baseline()
	click(t, tt, "Save")
	if open || chosen != 1 || changed != 1 {
		t.Fatalf("save: open %v, chosen %d, changed %d", open, chosen, changed)
	}
	cues(t, before, sound.Tap)

	open, chosen = true, -1
	td := ui.NewTester(func(c *ui.Context) {
		AlertDialog(c, "Notice", "Just fine.", &open,
			AlertDialogOptions{OnChosen: func(i int) { chosen = i }})
	}, 600, 400)
	click(t, td, "OK")
	if open || chosen != 0 {
		t.Fatalf("default: open %v, chosen %d", open, chosen)
	}
	panics(t, "no open", func() {
		render(func(c *ui.Context) { AlertDialog(c, "x", "y", nil, AlertDialogOptions{}) })
	})
}
