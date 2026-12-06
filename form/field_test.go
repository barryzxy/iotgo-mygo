package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFieldChainsDescriptionAndError(t *testing.T) {
	email := "nope"
	tt := ui.NewTester(func(c *ui.Context) {
		Field(c, "Email", func() { ui.TextInput(c, &email) }).
			Description("For receipts.").Error("Enter an email address.")
	}, 360, 200)
	tt.Frame()
	if !tt.HasText("Email") || !tt.HasText("For receipts.") {
		t.Fatalf("texts missing: %q", tt.Texts())
	}
	if !tt.HasText("Enter an email address.") {
		t.Fatalf("error text missing: %q", tt.Texts())
	}
	panics(t, "no label", func() {
		ui.Render(func(c *ui.Context) { Field(c, "", func() {}) }, 360, 200, 1)
	})
	panics(t, "no content", func() {
		ui.Render(func(c *ui.Context) { Field(c, "Email", nil) }, 360, 200, 1)
	})
}
