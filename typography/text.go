package typography

import "github.com/egoist/mygo/ui"

// Text draws plain text with no styling of its own.
func Text(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text)
}
