package typography

import "github.com/egoist/mygo/ui"

// Paragraph is wrapping body text with cross-fading changes.
func Paragraph(text string) ui.Element {
	return ui.Text(text).ContentTransition(ui.ContentTransition{})
}
