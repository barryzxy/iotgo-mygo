package chat

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Streaming shows a caret until its last block settles.
func TestStreamingMarkdownCaret(t *testing.T) {
	open := ui.NewTester(padded(func(c *ui.Context) {
		StreamingMarkdown(c, Message{Sender: "bot", Text: "one\n\ntwo", At: now})
	}), 400, 300)
	open.Frame()
	if _, ok := open.Find("streaming"); !ok {
		t.Errorf("open stream missing caret in %q", open.Texts())
	}

	done := ui.NewTester(padded(func(c *ui.Context) {
		StreamingMarkdown(c, Message{Sender: "bot", Text: "one\n\ntwo\n\n", At: now})
	}), 400, 300)
	done.Frame()
	if _, ok := done.Find("streaming"); ok {
		t.Error("settled stream should hide the caret")
	}
}
