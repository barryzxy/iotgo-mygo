package notes

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// PDF paper sizes in points (1 pt = 1/72 in).
const (
	PDFPaperA4     = "a4"
	PDFPaperLetter = "letter"
	PDFPaperA5     = "a5"
)

// PDFFormat is the page layout for NotePDF / NotePDFWith.
type PDFFormat struct {
	Paper     string // a4 | letter | a5; empty → a4
	Landscape bool
	MarginMM  float64 // page margin; 0 → 18 mm
	FontSize  float64 // body size in pt; 0 → 11
}

// DefaultPDFFormat returns A4 portrait with 18 mm margins and 11 pt type.
func DefaultPDFFormat() PDFFormat {
	return PDFFormat{Paper: PDFPaperA4, MarginMM: 18, FontSize: 11}
}

func (f PDFFormat) normalized() PDFFormat {
	out := f
	switch strings.ToLower(strings.TrimSpace(out.Paper)) {
	case PDFPaperLetter, "us-letter":
		out.Paper = PDFPaperLetter
	case PDFPaperA5:
		out.Paper = PDFPaperA5
	default:
		out.Paper = PDFPaperA4
	}
	if out.MarginMM <= 0 {
		out.MarginMM = 18
	}
	if out.MarginMM > 40 {
		out.MarginMM = 40
	}
	if out.FontSize <= 0 {
		out.FontSize = 11
	}
	if out.FontSize < 8 {
		out.FontSize = 8
	}
	if out.FontSize > 24 {
		out.FontSize = 24
	}
	return out
}

func (f PDFFormat) pageSize() (w, h float64) {
	switch f.Paper {
	case PDFPaperLetter:
		w, h = 612, 792
	case PDFPaperA5:
		w, h = 420, 595
	default:
		w, h = 595, 842
	}
	if f.Landscape {
		return h, w
	}
	return w, h
}

func mmToPt(mm float64) float64 { return mm * 72 / 25.4 }

// NotePDF builds a PDF with DefaultPDFFormat.
func NotePDF(title, md string) ([]byte, error) {
	return NotePDFWith(title, md, DefaultPDFFormat())
}

// NotePDFWith builds a multi-page PDF using the given page format.
// Layout follows the preview: headings/lists/callouts are rendered, not raw
// Markdown. Latin uses Helvetica (/Bold); CJK uses STSong-Light.
func NotePDFWith(title, md string, format PDFFormat) ([]byte, error) {
	f := format.normalized()
	pageW, pageH := f.pageSize()
	margin := mmToPt(f.MarginMM)
	fontSize := f.FontSize
	leading := fontSize * 1.45
	contentW := pageW - 2*margin
	if contentW < fontSize*4 {
		contentW = fontSize * 4
	}

	rows := pdfLayoutRows(title, md, contentW, fontSize)
	rowsPerPage := (pageH - 2*margin) / leading
	maxLines := int(rowsPerPage)
	if maxLines < 1 {
		maxLines = 1
	}
	var pages [][]pdfRow
	for len(rows) > 0 {
		n := maxLines
		if n > len(rows) {
			n = len(rows)
		}
		pages = append(pages, rows[:n])
		rows = rows[n:]
	}
	if len(pages) == 0 {
		pages = [][]pdfRow{{}}
	}
	return rebuildPDFWithPages(pages, func(i int) string {
		return pdfPageContentRows(pages[i], margin, pageH-margin, leading)
	}, pageW, pageH), nil
}

type pdfRun struct {
	text string
	cjk  bool
	bold bool
	size float64
}

type pdfRow struct {
	runs []pdfRun
}

func rebuildPDFWithPages(pages [][]pdfRow, contentAt func(int) string, pageW, pageH float64) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := []int{0}
	writeObj := func(body string) int {
		offsets = append(offsets, out.Len())
		n := len(offsets) - 1
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", n, body)
		return n
	}
	writeObj("<< /Type /Catalog /Pages 2 0 R >>")
	// Fonts occupy 3–6; page dicts are 8,10,12…
	pageDictNums := make([]int, len(pages))
	for i := range pages {
		pageDictNums[i] = 8 + 2*i
	}
	kids := make([]string, len(pages))
	for i, n := range pageDictNums {
		kids[i] = fmt.Sprintf("%d 0 R", n)
	}
	writeObj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	writeObj("<< /Type /Font /Subtype /Type0 /BaseFont /STSong-Light /Encoding /UniGB-UCS2-H /DescendantFonts [5 0 R] >>")
	writeObj("<< /Type /Font /Subtype /CIDFontType0 /BaseFont /STSong-Light /CIDSystemInfo << /Registry (Adobe) /Ordering (GB1) /Supplement 2 >> /DW 1000 >>")
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>")
	for i := range pages {
		c := contentAt(i)
		cObj := writeObj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(c), c))
		writeObj(fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Contents %d 0 R /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 6 0 R >> >> >>",
			pageW, pageH, cObj,
		))
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", len(offsets))
	out.WriteString("0000000000 65535 f \n")
	for i := 1; i < len(offsets); i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return out.Bytes()
}

func pdfFontName(run pdfRun) string {
	if run.cjk {
		return "F2"
	}
	if run.bold {
		return "F3"
	}
	return "F1"
}

func pdfPageContentRows(rows []pdfRow, left, top, leading float64) string {
	var b strings.Builder
	b.WriteString("BT\n")
	y := top
	for _, row := range rows {
		if len(row.runs) == 0 {
			y -= leading
			continue
		}
		x := left
		for _, run := range row.runs {
			if run.text == "" {
				continue
			}
			size := run.size
			if size <= 0 {
				size = 11
			}
			fmt.Fprintf(&b, "1 0 0 1 %.2f %.2f Tm\n", x, y)
			if run.cjk {
				fmt.Fprintf(&b, "/%s %.2f Tf\n<%s> Tj\n", pdfFontName(run), size, pdfUTF16Hex(run.text))
			} else {
				// Helvetica is Latin-1 only — strip anything outside WinAnsi.
				fmt.Fprintf(&b, "/%s %.2f Tf\n(%s) Tj\n", pdfFontName(run), size, pdfEscape(pdfLatin1(run.text)))
			}
			x += runWidth(run)
		}
		y -= leading
	}
	b.WriteString("ET\n")
	return b.String()
}

func pdfLatin1(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r <= 0xFF {
			b.WriteRune(r)
			continue
		}
		// Fall back so a stray glyph never dumps UTF-8 into Helvetica.
		b.WriteByte('?')
	}
	return b.String()
}

func pdfLayoutRows(title, md string, contentW, fontSize float64) []pdfRow {
	var out []pdfRow
	t := strings.TrimSpace(title)
	if t != "" && t != UntitledLabel {
		out = append(out, wrapRuns(pdfInlineRuns(t, fontSize*1.35, true), contentW)...)
		out = append(out, pdfRow{})
	}
	inFence := false
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		raw := strings.TrimRight(line, "\r")
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			out = append(out, wrapRuns(splitPDFRuns(raw, fontSize*0.92, false), contentW)...)
			continue
		}
		if trim == "" {
			out = append(out, pdfRow{})
			continue
		}
		if trim == "---" || trim == "***" || trim == "___" {
			out = append(out, wrapRuns([]pdfRun{{text: "— — —", cjk: true, size: fontSize * 0.85}}, contentW)...)
			continue
		}
		size := fontSize
		var runs []pdfRun
		if level, body, ok := pdfHeading(trim); ok {
			switch {
			case level <= 1:
				size = fontSize * 1.45
			case level == 2:
				size = fontSize * 1.25
			default:
				size = fontSize * 1.1
			}
			runs = pdfInlineRuns(body, size, true)
		} else if strings.HasPrefix(trim, "> ") || trim == ">" {
			body := strings.TrimSpace(strings.TrimPrefix(trim, ">"))
			for _, tag := range []string{"[!NOTE]", "[!TIP]", "[!WARNING]", "[!IMPORTANT]", "[!CAUTION]"} {
				if strings.HasPrefix(body, tag) {
					body = strings.TrimSpace(strings.TrimPrefix(body, tag))
					break
				}
			}
			if body == "" {
				continue
			}
			runs = append([]pdfRun{{text: "｜ ", cjk: true, size: size}}, pdfInlineRuns(body, size, false)...)
		} else if task, checked, body, ok := taskLine(trim); ok && task {
			mark := "☐ "
			if checked {
				mark = "☑ "
			}
			runs = append([]pdfRun{{text: mark, cjk: true, size: size}}, pdfInlineRuns(body, size, false)...)
		} else if item, ok := ulItem(trim); ok {
			runs = append([]pdfRun{{text: "• ", cjk: true, size: size}}, pdfInlineRuns(item, size, false)...)
		} else if item, ok := olItem(trim); ok {
			n := 0
			for n < len(trim) && trim[n] >= '0' && trim[n] <= '9' {
				n++
			}
			prefix := trim[:n+2] // "12. "
			runs = append(splitPDFRuns(prefix, size, false), pdfInlineRuns(item, size, false)...)
		} else {
			runs = pdfInlineRuns(trim, size, false)
		}
		out = append(out, wrapRuns(runs, contentW)...)
	}
	return out
}

func pdfHeading(line string) (level int, text string, ok bool) {
	trim := strings.TrimSpace(line)
	n := 0
	for n < len(trim) && trim[n] == '#' {
		n++
	}
	if n < 1 || n > 6 || n >= len(trim) || (trim[n] != ' ' && trim[n] != '\t') {
		return 0, "", false
	}
	return n, strings.TrimSpace(trim[n:]), true
}

func isCJKRune(r rune) bool {
	return r >= 0x2E80 || unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana)
}

// needsCJKFont is true for glyphs Helvetica cannot draw (CJK + common UI symbols).
func needsCJKFont(r rune) bool {
	if isCJKRune(r) {
		return true
	}
	switch r {
	case '•', '·', '☐', '☑', '│', '｜', '—', '–', '“', '”', '‘', '’', '…', '×', '±':
		return true
	}
	return r > 0xFF
}

// pdfInlineRuns parses preview-style inline Markdown into font runs.
// Marks are consumed (**bold**, [[wiki]], [text](url), `code`, ~~del~~); they are
// never painted as literal asterisks.
func pdfInlineRuns(s string, size float64, forceBold bool) []pdfRun {
	if s == "" {
		return nil
	}
	var out []pdfRun
	appendPlain := func(text string, bold bool) {
		if text == "" {
			return
		}
		out = append(out, splitPDFRuns(text, size, bold || forceBold)...)
	}
	i := 0
	for i < len(s) {
		if s[i] == '`' {
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				appendPlain(s[i+1:i+1+j], false)
				i += j + 2
				continue
			}
		}
		if strings.HasPrefix(s[i:], "[[") {
			if j := strings.Index(s[i+2:], "]]"); j >= 0 {
				inner := s[i+2 : i+2+j]
				if pipe := strings.IndexByte(inner, '|'); pipe >= 0 {
					inner = inner[pipe+1:]
				}
				appendPlain(strings.TrimSpace(inner), false)
				i += j + 4
				continue
			}
		}
		if strings.HasPrefix(s[i:], "![") {
			if alt, _, n, ok := parseMDLink(s[i:], true); ok {
				if alt == "" {
					alt = "[image]"
				}
				appendPlain(alt, false)
				i += n
				continue
			}
		}
		if s[i] == '[' {
			if text, _, n, ok := parseMDLink(s[i:], false); ok {
				appendPlain(text, false)
				i += n
				continue
			}
		}
		if strings.HasPrefix(s[i:], "**") {
			if j := strings.Index(s[i+2:], "**"); j >= 0 {
				appendPlain(s[i+2:i+2+j], true)
				i += j + 4
				continue
			}
		}
		if strings.HasPrefix(s[i:], "__") {
			if j := strings.Index(s[i+2:], "__"); j >= 0 {
				appendPlain(s[i+2:i+2+j], true)
				i += j + 4
				continue
			}
		}
		if strings.HasPrefix(s[i:], "~~") {
			if j := strings.Index(s[i+2:], "~~"); j >= 0 {
				appendPlain(s[i+2:i+2+j], false)
				i += j + 4
				continue
			}
		}
		if s[i] == '*' {
			if j := strings.IndexByte(s[i+1:], '*'); j >= 0 {
				appendPlain(s[i+1:i+1+j], false)
				i += j + 2
				continue
			}
		}
		// Gather plain text until the next inline mark.
		start := i
		for i < len(s) {
			if strings.HasPrefix(s[i:], "[[") || strings.HasPrefix(s[i:], "![") ||
				strings.HasPrefix(s[i:], "**") || strings.HasPrefix(s[i:], "__") ||
				strings.HasPrefix(s[i:], "~~") {
				break
			}
			if s[i] == '`' || s[i] == '[' || s[i] == '*' {
				break
			}
			_, n := utf8.DecodeRuneInString(s[i:])
			if n < 1 {
				n = 1
			}
			i += n
		}
		if i == start {
			_, n := utf8.DecodeRuneInString(s[i:])
			if n < 1 {
				n = 1
			}
			i += n
		}
		appendPlain(s[start:i], false)
	}
	return out
}

func splitPDFRuns(s string, size float64, bold bool) []pdfRun {
	if s == "" {
		return nil
	}
	var out []pdfRun
	var cur strings.Builder
	curCJK := false
	started := false
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		out = append(out, pdfRun{text: cur.String(), cjk: curCJK, bold: bold, size: size})
		cur.Reset()
	}
	for _, r := range s {
		cjk := needsCJKFont(r)
		if !started {
			curCJK = cjk
			started = true
		} else if cjk != curCJK {
			flush()
			curCJK = cjk
		}
		cur.WriteRune(r)
	}
	flush()
	return out
}

func runWidth(run pdfRun) float64 {
	size := run.size
	if size <= 0 {
		size = 11
	}
	w := 0.0
	for _, r := range run.text {
		if run.cjk || needsCJKFont(r) {
			w += size
			continue
		}
		switch {
		case r == ' ' || r == '\t':
			w += size * 0.33
		case r == 'i' || r == 'l' || r == 'I' || r == 'j' || r == 'f' || r == 't' || r == '\'' || r == '.':
			w += size * 0.32
		case r == 'm' || r == 'w' || r == 'M' || r == 'W':
			w += size * 0.90
		default:
			if run.bold {
				w += size * 0.66
			} else {
				w += size * 0.62
			}
		}
	}
	return w
}

func wrapRuns(runs []pdfRun, contentW float64) []pdfRow {
	if len(runs) == 0 {
		return []pdfRow{{}}
	}
	if contentW <= 0 {
		return []pdfRow{{runs: runs}}
	}
	var rows []pdfRow
	var cur []pdfRun
	curW := 0.0
	flush := func() {
		rows = append(rows, pdfRow{runs: cur})
		cur = nil
		curW = 0
	}
	for _, run := range runs {
		for _, piece := range splitRunToFit(run, contentW) {
			pw := runWidth(piece)
			if len(cur) > 0 && curW+pw > contentW {
				flush()
			}
			cur = append(cur, piece)
			curW += pw
		}
	}
	if len(cur) > 0 || len(rows) == 0 {
		flush()
	}
	return rows
}

func splitRunToFit(run pdfRun, contentW float64) []pdfRun {
	if runWidth(run) <= contentW || contentW <= 0 {
		return []pdfRun{run}
	}
	var out []pdfRun
	var cur strings.Builder
	curW := 0.0
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		out = append(out, pdfRun{text: cur.String(), cjk: run.cjk, bold: run.bold, size: run.size})
		cur.Reset()
		curW = 0
	}
	for _, r := range run.text {
		piece := pdfRun{text: string(r), cjk: run.cjk, bold: run.bold, size: run.size}
		w := runWidth(piece)
		if curW > 0 && curW+w > contentW {
			flush()
		}
		cur.WriteRune(r)
		curW += w
	}
	flush()
	if len(out) == 0 {
		return []pdfRun{run}
	}
	return out
}

func pdfEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `(`, `\(`)
	s = strings.ReplaceAll(s, `)`, `\)`)
	return s
}

// pdfUTF16Hex encodes s as UTF-16BE hex for UniGB-UCS2-H.
// No BOM: a leading FEFF was showing up as an extra wide gap at each CJK run.
func pdfUTF16Hex(s string) string {
	u := utf16.Encode([]rune(s))
	var b strings.Builder
	b.Grow(len(u) * 4)
	for _, c := range u {
		fmt.Fprintf(&b, "%04X", c)
	}
	return b.String()
}

// PDFPaperLabel is a stable English key for UI / i18n.
func PDFPaperLabel(paper string) string {
	switch strings.ToLower(strings.TrimSpace(paper)) {
	case PDFPaperLetter, "us-letter":
		return "Letter"
	case PDFPaperA5:
		return "A5"
	default:
		return "A4"
	}
}

// PDFPapers lists selectable paper keys.
func PDFPapers() []string { return []string{PDFPaperA4, PDFPaperLetter, PDFPaperA5} }
