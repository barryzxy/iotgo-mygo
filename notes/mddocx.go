package notes

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// NoteDOCX builds an OOXML .docx for a note. Keeps headings, paragraphs, lists,
// tables, code blocks and basic inline marks so Word/WPS can keep editing.
func NoteDOCX(title, md string) ([]byte, error) {
	body := markdownDOCXBody(title, md)
	return packDOCX(body)
}

func markdownDOCXBody(title, md string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
	b.WriteString(`<w:body>`)
	t := strings.TrimSpace(title)
	if t != "" && t != UntitledLabel {
		writeDOCXP(&b, t, "Title")
	}
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	i := 0
	for i < len(lines) {
		trim := strings.TrimSpace(lines[i])
		if trim == "" {
			i++
			continue
		}
		if strings.HasPrefix(trim, "```") {
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			for _, row := range code {
				writeDOCXCodeLine(&b, row)
			}
			continue
		}
		if startsTable(lines, i) {
			rows := []string{trim}
			i += 2
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				rows = append(rows, strings.TrimSpace(lines[i]))
				i++
			}
			writeDOCXTable(&b, rows)
			continue
		}
		if trim == "---" || trim == "***" || trim == "___" {
			b.WriteString(`<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="auto"/></w:pBdr></w:pPr></w:p>`)
			i++
			continue
		}
		if level, text, ok := headingLine(trim); ok {
			writeDOCXP(&b, text, "Heading"+strconv.Itoa(level))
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
			writeDOCXP(&b, strings.Join(quote, " "), "Quote")
			continue
		}
		if task, _, text, ok := taskLine(trim); ok && task {
			writeDOCXP(&b, "☐ "+text, "")
			i++
			continue
		}
		if item, ok := ulItem(trim); ok {
			writeDOCXP(&b, "• "+item, "")
			i++
			continue
		}
		if item, ok := olItem(trim); ok {
			writeDOCXP(&b, item, "")
			i++
			continue
		}
		// 与 MarkdownHTML 共用 startsTable 这一份判据：孤立的一行 | xxx 不是表格起手，得让它
		// 落进正文。否则外层表格分支不收、段落又躲着 | ，i 原地不动，DOCX 导出会把调用线程挂住。
		var para []string
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || strings.HasPrefix(t, "```") || startsTable(lines, i) ||
				t == "---" || t == "***" || t == "___" {
				break
			}
			if _, _, ok := headingLine(t); ok {
				break
			}
			if strings.HasPrefix(t, "> ") || t == ">" || isUL(t) || isOL(t) {
				break
			}
			if task, _, _, ok := taskLine(t); ok && task {
				break
			}
			para = append(para, t)
			i++
		}
		if len(para) > 0 {
			writeDOCXP(&b, strings.Join(para, " "), "")
			continue
		}
		// 没有任何一档吃掉这一行时至少推进行，不给不推进留口子。
		writeDOCXP(&b, trim, "")
		i++
	}
	b.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"/></w:sectPr>`)
	b.WriteString(`</w:body></w:document>`)
	return b.String()
}

func writeDOCXP(b *strings.Builder, text, style string) {
	b.WriteString("<w:p>")
	if style != "" {
		fmt.Fprintf(b, `<w:pPr><w:pStyle w:val="%s"/></w:pPr>`, xmlEscape(style))
	}
	writeDOCXRuns(b, text)
	b.WriteString("</w:p>")
}

func writeDOCXCodeLine(b *strings.Builder, text string) {
	b.WriteString(`<w:p><w:pPr><w:shd w:val="clear" w:fill="F5F6F7"/></w:pPr>`)
	b.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:eastAsia="Consolas"/><w:sz w:val="20"/></w:rPr>`)
	fmt.Fprintf(b, `<w:t xml:space="preserve">%s</w:t>`, xmlEscape(text))
	b.WriteString(`</w:r></w:p>`)
}

func writeDOCXRuns(b *strings.Builder, text string) {
	// Flatten inline marks into plain text for reliability across Word/WPS.
	plain := stripInlineMarks(text)
	b.WriteString(`<w:r><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:eastAsia="微软雅黑"/></w:rPr>`)
	fmt.Fprintf(b, `<w:t xml:space="preserve">%s</w:t>`, xmlEscape(plain))
	b.WriteString(`</w:r>`)
}

func writeDOCXTable(b *strings.Builder, rows []string) {
	if len(rows) == 0 {
		return
	}
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="0" w:type="auto"/><w:tblBorders>`)
	b.WriteString(`<w:top w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	b.WriteString(`<w:left w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	b.WriteString(`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	b.WriteString(`<w:right w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	b.WriteString(`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	b.WriteString(`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="auto"/>`)
	b.WriteString(`</w:tblBorders></w:tblPr>`)
	for _, row := range rows {
		b.WriteString("<w:tr>")
		for _, cell := range splitTableRow(row) {
			b.WriteString("<w:tc><w:p>")
			writeDOCXRuns(b, cell)
			b.WriteString("</w:p></w:tc>")
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
}

func stripInlineMarks(s string) string {
	repl := []struct{ a, b string }{
		{"**", ""}, {"__", ""}, {"~~", ""}, {"`", ""},
	}
	out := s
	for _, p := range repl {
		out = strings.ReplaceAll(out, p.a, p.b)
	}
	// Drop [text](url) → text
	for {
		i := strings.Index(out, "](")
		if i < 0 {
			break
		}
		open := strings.LastIndex(out[:i], "[")
		close := strings.Index(out[i:], ")")
		if open < 0 || close < 0 {
			break
		}
		out = out[:open] + out[open+1:i] + out[i+close+1:]
	}
	return out
}

func xmlEscape(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func packDOCX(documentXML string) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`,
		"word/_rels/document.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
</Relationships>`,
		"word/styles.xml":   docxStylesXML,
		"word/document.xml": documentXML,
	}
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(body)); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const docxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="56"/><w:szCs w:val="56"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="32"/><w:szCs w:val="32"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="24"/><w:szCs w:val="24"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading5"><w:name w:val="heading 5"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading6"><w:name w:val="heading 6"/><w:basedOn w:val="Normal"/>
    <w:rPr><w:b/><w:sz w:val="20"/><w:szCs w:val="20"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/>
    <w:pPr><w:ind w:left="420"/></w:pPr><w:rPr><w:i/></w:rPr></w:style>
  <w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/>
    <w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:eastAsia="微软雅黑"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>
</w:styles>`
