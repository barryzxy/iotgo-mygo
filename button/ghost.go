package button

import "github.com/egoist/mygo/ui"

// Ghost is transparent until hovered or pressed.
func Ghost(label string) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonGhost})
}
