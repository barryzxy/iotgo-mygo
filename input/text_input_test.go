package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 说明：A TextInput hands back the node that takes the typing, so what an app chains。
// onto it (name, Placeholder, 掩码, Enter) 落定 on a node that 读取 them。
// 而非 than dying on a 包装。
func TestTextInputIsTheEditableNode(t *testing.T) {
	value, submitted := "", 0
	tt := ui.NewTester(func() {
		field := TextInput(&value, TextInputOptions{Placeholder: "name@example.com", Password: true})
		field.Label("Email")
		field.OnSubmit(func() {
			submitted++
		})
	}, 400, 240)
	info, ok := tt.AccessNamed("Email")
	if !ok {
		t.Fatal("the field has no accessible name")
	}
	if !info.Password {
		t.Error("Password() left the field unmasked")
	}
	if info.Placeholder != "name@example.com" {
		t.Errorf("placeholder reads %q", info.Placeholder)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Type("secret")
	if value != "secret" {
		t.Fatalf("typing left the value %q", value)
	}
	tt.Key(0, ui.KeyEnter)
	if submitted == 0 {
		t.Error("Enter never reached the field")
	}
}

// Painting the icon over 字段 must not take 字段 away: the caret。
// still 落在on the node and the text still gets through。
func TestTextInputLeadingIcon(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		TextInput(&value, TextInputOptions{Placeholder: "Search", LeadingIcon: "search"}).Label("Search")
	}, 400, 240)
	info, ok := tt.AccessNamed("Search")
	if !ok {
		t.Fatal("the field has no accessible name")
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Type("ab")
	tt.Frame()
	if value != "ab" {
		t.Fatalf("typing into an icon field left it %q", value)
	}
	if info.Bounds.W < 60 {
		t.Errorf("field is %v wide, too narrow for an icon and text", info.Bounds.W)
	}
}
