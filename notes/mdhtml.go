package notes

import (
	"bytes"
	"fmt"
	"html"
	"strings"
)

// HTMLPage wraps a note body as a standalone HTML document (light/dark aware).
// Structure follows ArcMD's export.htmlPage idea: semantic article + basic typography.
func HTMLPage(title, bodyHTML string) string {
	t := html.EscapeString(strings.TrimSpace(title))
	if t == "" {
		t = UntitledLabel
	}
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"zh-CN\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<title>")
	b.WriteString(t)
	b.WriteString("</title>\n<style>\n")
	b.WriteString(`:root { color-scheme: light dark; }
body { margin: 0; background: #fff; color: #1f2329; font: 16px/1.65 -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", sans-serif; }
article { max-width: 760px; margin: 0 auto; padding: 48px 24px 96px; }
h1, h2, h3, h4, h5, h6 { font-weight: 600; margin: 1.4em 0 .5em; }
h1 { font-size: 2.1em; margin: .2em 0 .6em; }
p { margin: .5em 0; }
a { color: #336df4; }
blockquote { margin: .8em 0; padding: .2em 1em; border-left: 3px solid #dee0e3; color: #646a73; }
pre { background: #f5f6f7; border-radius: 8px; padding: 14px 16px; overflow: auto; font-size: 14px; }
code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; background: #f2f3f5; border-radius: 4px; padding: .1em .3em; }
pre code { background: none; padding: 0; }
table { border-collapse: collapse; margin: .8em 0; }
th, td { border: 1px solid #dee0e3; padding: 6px 12px; text-align: left; }
th { background: #f5f6f7; }
img { max-width: 100%; }
hr { border: 0; border-top: 1px solid #dee0e3; margin: 1.5em 0; }
ul.task { list-style: none; padding-left: 0; }
ul.task li { padding-left: 1.4em; }
@media (prefers-color-scheme: dark) {
 body { background: #1f2023; color: #e3e4e7; }
 pre, th, code { background: #2b2c30; }
 blockquote { border-color: #3a3b40; color: #a6a8ad; }
 th, td, hr { border-color: #3a3b40; }
 a { color: #6b9bff; }
}
`)
	b.WriteString("</style>\n</head>\n<body>\n<article>\n")
	b.WriteString(bodyHTML)
	b.WriteString("\n</article>\n</body>\n</html>\n")
	return b.String()
}

// NoteHTML renders a note to a full HTML page. md is the export body (usually NoteContent).
func NoteHTML(title, md string) string {
	return HTMLPage(title, MarkdownHTML(md))
}

// MarkdownHTML turns CommonMark-ish Markdown into an HTML fragment (no page shell).
func MarkdownHTML(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out strings.Builder
	i := 0
	for i < len(lines) {
		line := lines[i]
		trim := strings.TrimSpace(line)
		if trim == "" {
			i++
			continue
		}
		if strings.HasPrefix(trim, "```") {
			lang := strings.TrimSpace(strings.TrimPrefix(trim, "```"))
			i++
			var code strings.Builder
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code.WriteString(lines[i])
				code.WriteByte('\n')
				i++
			}
			if i < len(lines) {
				i++
			}
			out.WriteString("<pre><code")
			if lang != "" {
				fmt.Fprintf(&out, ` class="language-%s"`, html.EscapeString(lang))
			}
			out.WriteString(">")
			out.WriteString(html.EscapeString(code.String()))
			out.WriteString("</code></pre>\n")
			continue
		}
		if startsTable(lines, i) {
			rows := []string{trim}
			i++
			i++ // skip separator
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				rows = append(rows, strings.TrimSpace(lines[i]))
				i++
			}
			writeHTMLTable(&out, rows)
			continue
		}
		if trim == "---" || trim == "***" || trim == "___" {
			out.WriteString("<hr>\n")
			i++
			continue
		}
		if level, text, ok := headingLine(trim); ok {
			fmt.Fprintf(&out, "<h%d>%s</h%d>\n", level, inlineHTML(text), level)
			i++
			continue
		}
		if strings.HasPrefix(trim, "> ") || trim == ">" {
			var quote []string
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				if t == ">" {
					quote = append(quote, "")
					i++
					continue
				}
				if strings.HasPrefix(t, "> ") {
					quote = append(quote, strings.TrimPrefix(t, "> "))
					i++
					continue
				}
				break
			}
			out.WriteString("<blockquote><p>")
			out.WriteString(inlineHTML(strings.Join(quote, "\n")))
			out.WriteString("</p></blockquote>\n")
			continue
		}
		if task, checked, text, ok := taskLine(trim); ok && task {
			out.WriteString(`<ul class="task">`)
			for {
				box := "☐"
				if checked {
					box = "☑"
				}
				fmt.Fprintf(&out, "<li>%s %s</li>", box, inlineHTML(text))
				i++
				if i >= len(lines) {
					break
				}
				t := strings.TrimSpace(lines[i])
				var ok2 bool
				task, checked, text, ok2 = taskLine(t)
				if !ok2 || !task {
					break
				}
			}
			out.WriteString("</ul>\n")
			continue
		}
		if isUL(trim) || isOL(trim) {
			ordered := isOL(trim)
			if ordered {
				out.WriteString("<ol>\n")
			} else {
				out.WriteString("<ul>\n")
			}
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				var item string
				var ok bool
				if ordered {
					item, ok = olItem(t)
				} else {
					item, ok = ulItem(t)
				}
				if !ok {
					break
				}
				fmt.Fprintf(&out, "<li>%s</li>\n", inlineHTML(item))
				i++
			}
			if ordered {
				out.WriteString("</ol>\n")
			} else {
				out.WriteString("</ul>\n")
			}
			continue
		}
		// 段落兜底要把「这一行是不是表格起点」交给 startsTable 判，不能只看开头的 |：
		// 孤立的一行 | xxx（下一行不是分隔行，或它已是末行）既进不了上面的表格分支，
		// 又会在这一串条件里立刻 break，para 空着回到外层 for 时 i 一动没动 —— 整趟导出
		// 就在 UI 线程上转圈，表现是窗口卡死而不是报错。按 GFM，没有分隔行的管道行本来就是
		// 普通正文，所以这里让它落进 para 才是对的读法。
		var para []string
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || strings.HasPrefix(t, "```") || startsTable(lines, i) ||
				t == "---" || t == "***" || t == "___" ||
				func() bool { _, _, ok := headingLine(t); return ok }() ||
				strings.HasPrefix(t, "> ") || t == ">" || isUL(t) || isOL(t) {
				break
			}
			para = append(para, t)
			i++
		}
		if len(para) > 0 {
			out.WriteString("<p>")
			out.WriteString(inlineHTML(strings.Join(para, " ")))
			out.WriteString("</p>\n")
			continue
		}
		// 走到这里说明上面每一档都没吃这一行。宁可把它当正文吐出去，也绝不空手回到外层 for：
		// 兜住将来新增标记时同类的不推进。
		out.WriteString("<p>")
		out.WriteString(inlineHTML(trim))
		out.WriteString("</p>\n")
		i++
	}
	return out.String()
}

func headingLine(trim string) (level int, text string, ok bool) {
	if !strings.HasPrefix(trim, "#") {
		return 0, "", false
	}
	n := 0
	for n < len(trim) && trim[n] == '#' {
		n++
	}
	if n < 1 || n > 6 || n >= len(trim) || (trim[n] != ' ' && trim[n] != '\t') {
		return 0, "", false
	}
	return n, strings.TrimSpace(trim[n:]), true
}

func taskLine(trim string) (task, checked bool, text string, ok bool) {
	for _, p := range []string{"- [ ] ", "- [x] ", "- [X] ", "* [ ] ", "* [x] ", "* [X] "} {
		if strings.HasPrefix(trim, p) {
			return true, strings.Contains(p, "x") || strings.Contains(p, "X"), strings.TrimSpace(trim[len(p):]), true
		}
	}
	return false, false, "", false
}

func isUL(trim string) bool {
	_, ok := ulItem(trim)
	return ok
}

func ulItem(trim string) (string, bool) {
	for _, p := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(trim, p) {
			return strings.TrimSpace(trim[len(p):]), true
		}
	}
	return "", false
}

func isOL(trim string) bool {
	_, ok := olItem(trim)
	return ok
}

func olItem(trim string) (string, bool) {
	i := 0
	for i < len(trim) && trim[i] >= '0' && trim[i] <= '9' {
		i++
	}
	if i == 0 || i+1 >= len(trim) || trim[i] != '.' || trim[i+1] != ' ' {
		return "", false
	}
	return strings.TrimSpace(trim[i+2:]), true
}

// startsTable 认 GFM 表格的起手：管道行 + 紧跟一条分隔行。表格分支与段落兜底必须共用
// 这一个判据，否则「外层不认它是表格、段落又躲着它」就会把游标夹在中间出不去。
func startsTable(lines []string, i int) bool {
	return strings.HasPrefix(strings.TrimSpace(lines[i]), "|") &&
		i+1 < len(lines) && isTableSep(lines[i+1])
}

func isTableSep(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "|") {
		return false
	}
	for _, cell := range splitTableRow(t) {
		s := strings.TrimSpace(cell)
		if s == "" {
			continue
		}
		for _, r := range s {
			if r != '-' && r != ':' && r != ' ' {
				return false
			}
		}
	}
	return true
}

func splitTableRow(row string) []string {
	row = strings.TrimSpace(row)
	row = strings.TrimPrefix(row, "|")
	row = strings.TrimSuffix(row, "|")
	parts := strings.Split(row, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func writeHTMLTable(out *strings.Builder, rows []string) {
	if len(rows) == 0 {
		return
	}
	out.WriteString("<table>\n<thead><tr>")
	for _, c := range splitTableRow(rows[0]) {
		fmt.Fprintf(out, "<th>%s</th>", inlineHTML(c))
	}
	out.WriteString("</tr></thead>\n<tbody>\n")
	for _, row := range rows[1:] {
		out.WriteString("<tr>")
		for _, c := range splitTableRow(row) {
			fmt.Fprintf(out, "<td>%s</td>", inlineHTML(c))
		}
		out.WriteString("</tr>\n")
	}
	out.WriteString("</tbody></table>\n")
}

func inlineHTML(s string) string {
	// Order: code spans, images, links, then bold/italic on remaining text pieces.
	var b bytes.Buffer
	i := 0
	for i < len(s) {
		if s[i] == '`' {
			j := strings.IndexByte(s[i+1:], '`')
			if j >= 0 {
				b.WriteString("<code>")
				b.WriteString(html.EscapeString(s[i+1 : i+1+j]))
				b.WriteString("</code>")
				i += j + 2
				continue
			}
		}
		if strings.HasPrefix(s[i:], "![") {
			if alt, url, n, ok := parseMDLink(s[i:], true); ok {
				fmt.Fprintf(&b, `<img src="%s" alt="%s">`, html.EscapeString(url), html.EscapeString(alt))
				i += n
				continue
			}
		}
		if s[i] == '[' {
			if text, url, n, ok := parseMDLink(s[i:], false); ok {
				fmt.Fprintf(&b, `<a href="%s">%s</a>`, html.EscapeString(url), html.EscapeString(text))
				i += n
				continue
			}
		}
		if strings.HasPrefix(s[i:], "**") {
			if j := strings.Index(s[i+2:], "**"); j >= 0 {
				b.WriteString("<strong>")
				b.WriteString(html.EscapeString(s[i+2 : i+2+j]))
				b.WriteString("</strong>")
				i += j + 4
				continue
			}
		}
		if s[i] == '*' {
			if j := strings.IndexByte(s[i+1:], '*'); j >= 0 {
				b.WriteString("<em>")
				b.WriteString(html.EscapeString(s[i+1 : i+1+j]))
				b.WriteString("</em>")
				i += j + 2
				continue
			}
		}
		if strings.HasPrefix(s[i:], "~~") {
			if j := strings.Index(s[i+2:], "~~"); j >= 0 {
				b.WriteString("<del>")
				b.WriteString(html.EscapeString(s[i+2 : i+2+j]))
				b.WriteString("</del>")
				i += j + 4
				continue
			}
		}
		// Escape one rune.
		r, size := decodeRune(s[i:])
		b.WriteString(html.EscapeString(string(r)))
		i += size
	}
	return b.String()
}

func parseMDLink(s string, image bool) (text, url string, n int, ok bool) {
	start := 0
	if image {
		if !strings.HasPrefix(s, "![") {
			return "", "", 0, false
		}
		start = 1
	} else if !strings.HasPrefix(s, "[") {
		return "", "", 0, false
	}
	closeBracket := strings.IndexByte(s[start+1:], ']')
	if closeBracket < 0 {
		return "", "", 0, false
	}
	closeBracket += start + 1
	if closeBracket+1 >= len(s) || s[closeBracket+1] != '(' {
		return "", "", 0, false
	}
	closeParen := strings.IndexByte(s[closeBracket+2:], ')')
	if closeParen < 0 {
		return "", "", 0, false
	}
	text = s[start+1 : closeBracket]
	url = s[closeBracket+2 : closeBracket+2+closeParen]
	return text, url, closeBracket + 2 + closeParen + 1, true
}

func decodeRune(s string) (r rune, size int) {
	if s == "" {
		return 0, 0
	}
	r = rune(s[0])
	if r < 0x80 {
		return r, 1
	}
	// Multi-byte UTF-8.
	for size = 1; size < len(s) && size < 4; size++ {
		if s[size]&0xC0 != 0x80 {
			break
		}
	}
	rs := []rune(s[:size])
	if len(rs) == 0 {
		return rune(s[0]), 1
	}
	return rs[0], size
}
