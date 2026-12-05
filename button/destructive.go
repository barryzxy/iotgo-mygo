package button

import "github.com/egoist/mygo/ui"

// Destructive is a danger button with a delete cue.
func Destructive(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonOptions{Variant: ButtonDestructive})
}
