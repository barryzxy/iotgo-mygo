package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A TextInput hands back the node that takes the typing, so what an app chains
// onto it (name, placeholder, mask, Enter) lands on a node that reads them
// rather than dying on a wrapper.
func TestTextInputIsTheEditableNode(t *testing.T) {
	value, submitted := "", 0
	tt := ui.NewTester(func() {
		field := TextInput(&value, TextInputOptions{Placeholder: "name@example.com"}).
			Password(true).Label("Email")
		// TODO(mygo 1.0): this handler changes submitted, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		field.OnSubmit(func() {
			submitted++
		})
	}, 400, 240)
	info, ok := tt.Access("Email")
	if !ok {
		t.Fatal("the field has no accessible name")
	}
	if !info.Password {
		t.Error("Password() left the field unmasked")
	}
	if info.Placeholder != "name@example.com" {
		t.Errorf("placeholder reads %q", info.Placeholder)
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Type("secret")
	if value != "secret" {
		t.Fatalf("typing left the value %q", value)
	}
	tt.Key(0, ui.KeyEnter)
	if submitted == 0 {
		t.Error("Enter never reached the field")
	}
}

// Painting the icon over the field must not take the field away: the caret
// still lands on the node and the text still gets through.
func TestTextInputLeadingIcon(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		TextInput(&value, TextInputOptions{Placeholder: "Search", LeadingIcon: "search"}).Label("Search")
	}, 400, 240)
	info, ok := tt.Access("Search")
	if !ok {
		t.Fatal("the field has no accessible name")
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Type("ab")
	tt.Frame()
	if value != "ab" {
		t.Fatalf("typing into an icon field left it %q", value)
	}
	if info.Bounds.W < 60 {
		t.Errorf("field is %v wide, too narrow for an icon and text", info.Bounds.W)
	}
}
