package button

import "github.com/egoist/mygo/ui"

// Solid is an accent button with animated hover and press.
func Solid(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonOptions{Variant: ButtonSolid})
}
