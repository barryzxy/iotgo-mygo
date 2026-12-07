package button

import "github.com/egoist/mygo/ui"

// TextButton is an inline text action with animated color.
func TextButton(label string) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonText})
}
