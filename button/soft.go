package button

import "github.com/egoist/mygo/ui"

// Soft is an accent-tinted button with animated hover and press.
func Soft(label string) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonSoft})
}
