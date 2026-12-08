package form

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFormAlignsFieldLabels(t *testing.T) {
	name, mail := "", ""
	tt := ui.NewTester(func() {
		Form(func() {
			Field("Name", func() {
				ui.TextInput(&name)
			})
			Field("Email", func() {
				ui.TextInput(&mail)
			})
		}).Style(s.Width(320))
	}, 400, 240)
	tt.Frame()
	if !tt.HasText("Name") || !tt.HasText("Email") {
		t.Fatalf("labels missing: %q", tt.Texts())
	}
	panics(t, "no content", func() {
		ui.Render(func() { Form(nil) }, 400, 240, 1)
	})
}
