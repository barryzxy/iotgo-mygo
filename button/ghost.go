package button

import "github.com/egoist/mygo/ui"

// Ghost is transparent until hovered or pressed.
func Ghost(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonOptions{Variant: ButtonGhost})
}
