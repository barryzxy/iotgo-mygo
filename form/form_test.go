package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormAlignsFieldLabels(t *testing.T) {
	name, mail := "", ""
	tt := ui.NewTester(func(c *ui.Context) {
		Form(c, func() {
			Field(c, "Name", func() { ui.TextInput(c, &name) })
			Field(c, "Email", func() { ui.TextInput(c, &mail) })
		}).Width(320)
	}, 400, 240)
	tt.Frame()
	if !tt.HasText("Name") || !tt.HasText("Email") {
		t.Fatalf("labels missing: %q", tt.Texts())
	}
	panics(t, "no content", func() {
		ui.Render(func(c *ui.Context) { Form(c, nil) }, 400, 240, 1)
	})
}
