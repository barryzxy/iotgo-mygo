package button

import "github.com/egoist/mygo/ui"

// Outline is a bordered button with animated border color.
func Outline(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonOptions{Variant: ButtonOutline})
}
