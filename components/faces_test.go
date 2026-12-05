package components

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/egoist/mygo/ui"
)

// TestToolbarFacesShareOneHeight is the toolbar contract: a field, a drop-down
// and the buttons beside it are one face tall, so a row of them reads as a
// single line. The field once took a taller padding than its neighbours, and a
// button without a border was two DIP shy of one with it, so every page's
// toolbar came out jagged.
//
// The text face lands on 32.62 DIP - a line box plus one and a half Space of
// padding each side plus the border's DIP - and the icon square is asked to be
// 32 across, so it sits inside the same line rather than on a step of its own.
// Dense faces are the contract's second step and are checked to stay under it.
func TestToolbarFacesShareOneHeight(t *testing.T) {
	s := "abc"
	sel := "cloud"
	view := func(c *ui.Context) {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			input.TextBox(c.Key("face-field"), &s, input.TextBoxOptions{}).Label("face-field")
			ChooseFixed[string](c, "face-list", "face-list", 120, &sel,
				[]string{"cloud"}, func(v string) string { return v })
			button.Button(c, "face-go", button.ButtonOptions{}).Label("face-go")
			button.IconButton(c, "face-icon", "search", button.IconButtonOptions{}).Label("face-icon")
			button.Button(c, "face-dense", button.ButtonOptions{Dense: true}).Label("face-dense")
		})
	}
	tt := ui.NewTester(view, 900, 120)
	tt.Advance(2 * time.Second)
	height := func(name string) float32 {
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("%s is not in the tree", name)
		}
		return info.Bounds.H
	}
	want := height("face-go")
	// A DIP is the slack the icon square's round number and the text line box's
	// fraction leave between them; anything past that is a face on its own line.
	for _, name := range []string{"face-field", "face-list", "face-icon"} {
		if got := height(name); got < want-1 || got > want+1 {
			t.Errorf("%s is %v tall beside %v", name, got, want)
		}
	}
	if got := height("face-dense"); got >= want {
		t.Errorf("dense face is %v tall, no shorter than the %v it should nest inside", got, want)
	}
}
