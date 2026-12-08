package content

import "github.com/egoist/mygo/ui"

// MarkdownStreamOptions are the options of MarkdownStream, shared whole
// with Markdown; only Reveal takes effect here.
type MarkdownStreamOptions = MarkdownOptions

// MarkdownStream shows Markdown still being written, revealing it block by
// block, as a model reply streams in. An empty src is fine: it fills up.
// src may be a string, or a function, signal or memo of one, followed.
func MarkdownStream[V ui.StringValue](src V, o MarkdownStreamOptions) ui.Element {
	return markdownCard(src, o, true)
}
