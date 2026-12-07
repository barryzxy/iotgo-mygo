package typography

import "github.com/egoist/mygo/ui"

// Paragraph is wrapping body text with cross-fading changes.
//
// 同 Title：收 ui.StringValue，文案才跟得上信号。
func Paragraph[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).ContentTransition(ui.ContentTransition{})
}
