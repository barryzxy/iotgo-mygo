package form

import (
	"github.com/egoist/mygo/ui"
)

// Form lays its Fields macOS-style: labels in one right-aligned column beside
// the controls, level with their first line. content builds the fields.
func Form(c *ui.Context, content func()) ui.Element {
	if content == nil {
		panic("form: Form needs content")
	}
	return ui.Form(c, content)
}
