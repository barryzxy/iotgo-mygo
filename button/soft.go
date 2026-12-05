package button

import "github.com/egoist/mygo/ui"

// Soft is an accent-tinted button with animated hover and press.
func Soft(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonOptions{Variant: ButtonSoft})
}
