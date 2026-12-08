package content

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestStyleMarkdownPassesThrough(t *testing.T) {
	opts := &markdown.Options{}
	styleMarkdown(opts, MarkdownOptions{
		Frontmatter: true,
		WrapCode:    true,
		OnLink:      func(string) {},
	})
	if opts.Extensions&parser.ExtFrontmatter == 0 {
		t.Error("frontmatter extension not enabled")
	}
	if !opts.WrapCode || opts.OnLink == nil {
		t.Error("options lost on the way to the native struct")
	}
	zero := &markdown.Options{}
	styleMarkdown(zero, MarkdownOptions{})
	if zero.Theme != nil || zero.Extensions != 0 || zero.OnLink != nil || zero.WrapCode {
		t.Error("zero options changed the native defaults")
	}
}

func TestMarkdownWithFrontmatter(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Markdown("---\ntitle: t\n---\n\nBody after front matter.",
			MarkdownOptions{Title: "note.md", Frontmatter: true})
	}), 640, 480)
	settles(t, tt)
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "note.md") || !strings.Contains(joined, "Body after front matter") {
		t.Fatalf("texts %q, want title bar and body", joined)
	}
	panics(t, "needs text", func() { Markdown("   ", MarkdownOptions{}) })
}

func TestMarkdownStreamReveals(t *testing.T) {
	// 流式的正文走信号：视图装配一次，后到的文字靠它跟进，空的开头不能炸。
	doc := ui.NewSignal("")
	tt := ui.NewTester(padded(func() {
		MarkdownStream(doc, MarkdownOptions{Title: "reply"})
	}), 640, 480)
	tt.Frame() // an empty source must render, not panic
	doc.Set("# Heading one\n\nBody words arrive here.")
	tt.Frame()
	settles(t, tt)
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "reply") || !strings.Contains(joined, "Heading one") {
		t.Fatalf("texts %q, want title bar and heading once revealed", joined)
	}
}
