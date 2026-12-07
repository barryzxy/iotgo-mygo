package choice

import (
	"github.com/egoist/mygo/ui"
)

// Segmented is Segments under MyGo's native name; both stay in sync.
func Segmented(label string, labels []string, selected *int) ui.Element {
	return Segments(label, labels, selected)
}
