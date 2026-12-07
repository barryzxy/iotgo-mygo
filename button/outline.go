package button

import "github.com/egoist/mygo/ui"

// Outline is a bordered button with animated border color.
func Outline(label string) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonOutline})
}
