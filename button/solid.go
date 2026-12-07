package button

import "github.com/egoist/mygo/ui"

// Solid is an accent button with animated hover and press.
func Solid(label string) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonSolid})
}
