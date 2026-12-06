package choice

import (
	"github.com/egoist/mygo/ui"
)

// Segmented is Segments under MyGo's native name; both stay in sync.
func Segmented(c *ui.Context, label string, labels []string, selected *int) ui.Element {
	return Segments(c, label, labels, selected)
}
