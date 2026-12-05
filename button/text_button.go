package button

import "github.com/egoist/mygo/ui"

// TextButton is an inline text action with animated color.
func TextButton(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonOptions{Variant: ButtonText})
}
