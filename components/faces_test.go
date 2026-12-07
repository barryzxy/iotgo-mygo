package components

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// facesRow draws the toolbar faces in one line and returns a tester after the
// layout settles, so both height tests read the same tree.
func facesRow(spacing float32, s, sel *string) *ui.Tester {
	view := func() {
		c := ui.Current()
		if spacing > 0 {
			if th := *c.Theme(); th.Spacing != spacing {
				th.Spacing = spacing
				c.SetTheme(&th)
			}
		}
		ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			input.TextInput(c.Key("face-field"), s, input.TextInputOptions{}).Label("face-field")
			ChooseFixed[string]("face-list", "face-list", 120, sel,
				[]string{"cloud"}, func(v string) string { return v })
			button.Button("face-go", button.ButtonOptions{}).Label("face-go")
			button.IconButton("face-icon", "search", button.IconButtonOptions{}).Label("face-icon")
			button.Button("face-dense", button.ButtonOptions{Dense: true}).Label("face-dense")
		})
	}
	tt := ui.NewTester(view, 900, 200)
	tt.Advance(2 * time.Second)
	return tt
}

// faceHeight reads a face's settled height from the accessibility tree.
func faceHeight(t *testing.T, tt *ui.Tester, name string) float32 {
	t.Helper()
	info, ok := tt.Access(name)
	if !ok {
		t.Fatalf("%s is not in the tree", name)
	}
	return info.Bounds.H
}

// TestToolbarFacesShareOneHeight is the toolbar contract at the default density:
// a field, a drop-down, an icon button and the buttons beside it are one face
// tall, so a row of them reads as a single line. The field once took a taller
// padding than its neighbours, and a button without a border was two DIP shy of
// one with it, so every page's toolbar came out jagged.
//
// The text face lands on 32.62 DIP - a line box plus one and a half Space of
// padding each side plus the border's DIP - and the icon square is asked to be
// 32 across, so it sits inside the same line rather than on a step of its own.
// Dense faces are the contract's second step and are checked to stay under it.
func TestToolbarFacesShareOneHeight(t *testing.T) {
	s, sel := "abc", "cloud"
	tt := facesRow(0, &s, &sel)
	want := faceHeight(t, tt, "face-go")
	// A DIP is the slack the icon square's round number and the text line box's
	// fraction leave between them; anything past that is a face on its own line.
	for _, name := range []string{"face-field", "face-list", "face-icon"} {
		if got := faceHeight(t, tt, name); got < want-1 || got > want+1 {
			t.Errorf("%s is %v tall beside %v", name, got, want)
		}
	}
	if got := faceHeight(t, tt, "face-dense"); got >= want {
		t.Errorf("dense face is %v tall, no shorter than the %v it should nest inside", got, want)
	}
}

// TestTextFacesScaleTogetherAcrossDensity is the density half of the contract:
// the field, the drop-down and the button all route their vertical padding
// through theme.ControlPadY (a Space multiple), so bumping Spacing moves them as
// one row. A face that hard-capped a DIP padding instead would still match at
// the default and fall out of line the moment the host changes density - which
// is exactly what this loop would catch.
//
// The icon button is deliberately left out: its slot is a fixed Space(8) square
// (see button.IconButton), tuned to sit level with the text line at the default
// density but not derived from the line box, so it tracks density at a different
// rate by design. Its alignment is asserted only in the default-density test.
func TestTextFacesScaleTogetherAcrossDensity(t *testing.T) {
	for _, spacing := range []float32{4, 6, 8} {
		t.Run(fmt.Sprintf("spacing-%v", spacing), func(t *testing.T) {
			s, sel := "abc", "cloud"
			tt := facesRow(spacing, &s, &sel)
			want := faceHeight(t, tt, "face-go")
			for _, name := range []string{"face-field", "face-list"} {
				if got := faceHeight(t, tt, name); got < want-1 || got > want+1 {
					t.Errorf("spacing %v: %s is %v tall beside %v", spacing, name, got, want)
				}
			}
			if got := faceHeight(t, tt, "face-dense"); got >= want {
				t.Errorf("spacing %v: dense face is %v tall, no shorter than the %v it should nest inside", spacing, got, want)
			}
		})
	}
}
