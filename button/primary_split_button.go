package button

import (
	"github.com/egoist/mygo/ui"
)

// PrimarySplitButton is SplitButton under MyGo's native name; both stay in sync.
// The native one returns handle parts; the library keeps SplitButton's pair shape.
func PrimarySplitButton(c *ui.Context, label string, targets []string, selected *int) (root, main ui.Element) {
	return SplitButton(c, label, targets, selected)
}
