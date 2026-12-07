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
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep name in a *ui.Signal and pass it
				ui.TextInput(&name)
			})
			Field("Email", func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep mail in a *ui.Signal and pass it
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
