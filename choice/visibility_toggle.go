package choice

import "github.com/egoist/mygo/ui"

// VisibilityToggle is an eye that opens and closes.
func VisibilityToggle(label string, visible *bool) ui.Element {
	return iconToggle("VisibilityToggle", label, "eye-off", "eye", visible, 0)
}
