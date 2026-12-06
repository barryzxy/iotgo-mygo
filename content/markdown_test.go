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
	tt := ui.NewTester(padded(func(c *ui.Context) {
		Markdown(c, "---\ntitle: t\n---\n\nBody after front matter.",
			MarkdownOptions{Title: "note.md", Frontmatter: true})
	}), 640, 480)
	settles(t, tt)
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "note.md") || !strings.Contains(joined, "Body after front matter") {
		t.Fatalf("texts %q, want title bar and body", joined)
	}
	panics(t, "needs text", func(c *ui.Context) { Markdown(c, "   ", MarkdownOptions{}) })
}

func TestMarkdownStreamReveals(t *testing.T) {
	doc := ""
	tt := ui.NewTester(padded(func(c *ui.Context) {
		MarkdownStream(c, doc, MarkdownOptions{Title: "reply"})
	}), 640, 480)
	tt.Frame() // an empty source must render, not panic
	doc = "# Heading one\n\nBody words arrive here."
	tt.Frame()
	settles(t, tt)
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "reply") || !strings.Contains(joined, "Heading one") {
		t.Fatalf("texts %q, want title bar and heading once revealed", joined)
	}
}
