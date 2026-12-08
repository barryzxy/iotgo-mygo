package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFieldChainsDescriptionAndError(t *testing.T) {
	email := "nope"
	tt := ui.NewTester(func() {
		Field("Email", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep email in a *ui.Signal and pass it
			ui.TextInput(&email)
		}).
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
		ui.Render(func() { Field("", func() {}) }, 360, 200, 1)
	})
	panics(t, "no content", func() {
		ui.Render(func() { Field("Email", nil) }, 360, 200, 1)
	})
}
