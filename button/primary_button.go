package button

import (
	"github.com/egoist/mygo/ui"
)

// PrimaryButton is Solid under MyGo's native name; both stay in sync.
func PrimaryButton(c *ui.Context, label string) ui.Element {
	return Solid(c, label)
}
