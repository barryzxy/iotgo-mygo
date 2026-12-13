package notes

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestNoteHTMLContainsHeadingAndParagraph(t *testing.T) {
	html := NoteHTML("标题", "# 标题\n\n一段正文 **加粗**\n")
	if !strings.Contains(html, "<html") || !strings.Contains(html, "一段正文") {
		t.Fatalf("html missing body: %s", html[:min(200, len(html))])
	}
	if !strings.Contains(html, "<strong>") {
		t.Fatalf("expected bold markup in html")
	}
}

func TestNoteDOCXIsZipWithDocument(t *testing.T) {
	data, err := NoteDOCX("Report", "# Report\n\nHello\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 22 || !bytes.HasPrefix(data, []byte("PK")) {
		t.Fatalf("not a zip: %d bytes", len(data))
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing word/document.xml")
	}
}

func TestNotePDFHasHeader(t *testing.T) {
	data, err := NotePDF("测试", "# 测试\n\n中文与 Latin\n")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("missing PDF header: %q", data[:min(16, len(data))])
	}
	if !bytes.Contains(data, []byte("%%%%EOF")) && !bytes.Contains(data, []byte("%%EOF")) {
		t.Fatal("missing EOF marker")
	}
}

func TestNotePDFWithLandscapeLetter(t *testing.T) {
	data, err := NotePDFWith("Wide", "hello world\n", PDFFormat{
		Paper: PDFPaperLetter, Landscape: true, MarginMM: 12, FontSize: 14,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatal("bad header")
	}
	// Landscape Letter MediaBox is 792 × 612.
	if !bytes.Contains(data, []byte("792.00 612.00")) && !bytes.Contains(data, []byte("792 612")) {
		t.Fatalf("expected landscape letter media box in %q", data[len(data)-200:])
	}
}

func TestNotePDFMixesFontsAndStripsHeadingMarks(t *testing.T) {
	data, err := NotePDF("题", "## 双链 / Links\n\n写下 [[某篇]] 与 Latin.\n")
	if err != nil {
		t.Fatal(err)
	}
	// Mixed line must switch fonts — CJK alone used to stretch Latin to full-em width.
	if !bytes.Contains(data, []byte("/F1 ")) || !bytes.Contains(data, []byte("/F2 ")) {
		t.Fatal("expected both Helvetica (F1) and STSong (F2) in the content stream")
	}
	// Heading hashes must not be painted.
	if bytes.Contains(data, []byte("(## ")) || bytes.Contains(data, []byte("<00230023")) {
		t.Fatal("markdown heading marks should be stripped for print")
	}
}

func TestNotePDFRendersPreviewNotRawMarkdown(t *testing.T) {
	data, err := NotePDF("说明", "- **打开方式**：顶栏 Notebook\n\n上面那颗图标是新写一篇。\n")
	if err != nil {
		t.Fatal(err)
	}
	// Asterisks must not appear as painted Latin text.
	if bytes.Contains(data, []byte("(**")) || bytes.Contains(data, []byte("**)")) || bytes.Contains(data, []byte("(**打开")) {
		t.Fatal("bold markers must be consumed like the preview, not painted")
	}
	if !bytes.Contains(data, []byte("/F3 ")) {
		t.Fatal("expected Helvetica-Bold (F3) for **bold** runs")
	}
	// Bullet is drawn via STSong, not as a broken Helvetica glyph.
	if bytes.Contains(data, []byte("(•")) {
		t.Fatal("bullet must not go through Helvetica Latin-1")
	}
}

// TestMarkdownParsersConsumeOrphanPipeRow 钉住一处死循环回归：一行不属于任何表格的 | 开头
// （下一行不是分隔行，或者它已经是末行）原本既不满足外层表格分支，又在段落兜底的第一条
// 判据上立刻 break，para 空着回到外层 for 时游标一动没动 —— 导出不是在报错，而是把调用它
// 的 UI 线程挂死。修完按 GFM 把这一行当正文吃进去，三个解析器都必须返回。
func TestMarkdownParsersConsumeOrphanPipeRow(t *testing.T) {
	cases := []struct {
		name string
		md   string
		want string
	}{
		{"row-between-paragraphs", "前一段\n| 孤立的一行\n后一段\n", "孤立的一行"},
		{"row-as-last-line", "# 题\n\n| a | b |\n| 没有分隔行 |\n", "没有分隔行"},
		{"only-a-pipe-row", "| 整篇就这一行 |\n", "整篇就这一行"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			html := mustFinish(t, "MarkdownHTML", func() string { return MarkdownHTML(tc.md) })
			if !strings.Contains(html, tc.want) {
				t.Errorf("MarkdownHTML 把这一行丢了：%q", html)
			}
			// 真表格还得是表格，别把修死循环修成不认表格。
			if strings.Contains(MarkdownHTML("| a |\n| --- |\n| 1 |\n"), "<p>| a |") {
				t.Error("带分隔行的表格被降级成了正文")
			}
			docx := mustFinish(t, "markdownDOCXBody", func() string { return markdownDOCXBody("T", tc.md) })
			if !strings.Contains(docx, tc.want) {
				t.Errorf("markdownDOCXBody 把这一行丢了：%q", docx)
			}
			mustFinishAny(t, "pdfLayoutRows", func() { _ = pdfLayoutRows("T", tc.md, 400, 12) })
		})
	}
}

// mustFinish 跑一个纯字符串转换，超时即判失败：这里要断言的是「它会回来」，
// 直接调用会在回归时把整个测试二进制拖到 go test 的全局超时。
func mustFinish(t *testing.T, what string, run func() string) string {
	t.Helper()
	ch := make(chan string, 1)
	go func() { ch <- run() }()
	select {
	case got := <-ch:
		return got
	case <-time.After(3 * time.Second):
		t.Fatalf("%s hung on this input", what)
		return ""
	}
}

// mustFinishAny 是给不返回字符串的那一档（pdf 排版）用的同一条超时。
func mustFinishAny(t *testing.T, what string, run func()) {
	t.Helper()
	ch := make(chan struct{})
	go func() { run(); close(ch) }()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatalf("%s hung on this input", what)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
