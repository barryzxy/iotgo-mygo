package button

import "github.com/egoist/mygo/ui"

// Destructive is a danger button with a delete cue.
func Destructive(label string) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonDestructive})
}
