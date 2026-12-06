package form

import (
	"github.com/egoist/mygo/ui"
)

// Field labels the control content builds; clicking the label focuses or toggles
// it. Chain Description and Error on the returned element, as native does.
func Field(c *ui.Context, label string, content func()) ui.Element {
	if label == "" || content == nil {
		panic("form: Field needs a label and content")
	}
	return ui.Field(c, label, content)
}
