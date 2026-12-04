// Package mdstream segments growing Markdown into stable blocks.
package mdstream

import "strings"

// Kind labels a top-level Markdown block.
type Kind uint8

// Block kinds recognized while segmenting.
const (
	KindParagraph Kind = iota
	KindHeading
	KindCode
	KindList
	KindQuote
	KindThematic
)

// Block is one chunk of source with a settled flag.
type Block struct {
	Kind    Kind
	Text    string
	Lang    string
	Settled bool
}

// Stream accumulates Markdown chunks and reports block boundaries.
type Stream struct {
	buf strings.Builder
}

// New returns an empty streaming buffer.
func New() *Stream { return &Stream{} }

// Write appends the next chunk to the stream.
func (s *Stream) Write(delta string) { s.buf.WriteString(delta) }

// Reset clears the accumulated text.
func (s *Stream) Reset() { s.buf.Reset() }

// Len returns the buffered byte length.
func (s *Stream) Len() int { return s.buf.Len() }

// Text returns the whole buffered source.
func (s *Stream) Text() string { return s.buf.String() }

// Blocks segments the buffered source into blocks.
func (s *Stream) Blocks() []Block { return Segment(s.Text()) }

// Segment splits text at blank lines and keeps fences whole.
func Segment(text string) []Block {
	// A trailing newline is a cursor, not a separator.
	if strings.HasSuffix(text, "\n") && !strings.HasSuffix(text, "\n\n") {
		text = text[:len(text)-1]
	}
	lines := strings.Split(text, "\n")
	var out []Block
	for i := 0; i < len(lines); {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			block, next := fence(lines, i)
			out = append(out, block)
			i = next
			continue
		}
		if isThematic(trimmed) {
			out = append(out, Block{Kind: KindThematic, Text: lines[i], Settled: true})
			i++
			continue
		}
		start := i
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			i++
		}
		body := lines[start:i]
		// A later blank line proves the block is closed.
		out = append(out, Block{Kind: classify(body[0]), Text: strings.Join(body, "\n"), Settled: i < len(lines)})
	}
	return out
}

// fence reads a code block from line i.
func fence(lines []string, i int) (Block, int) {
	first := strings.TrimSpace(lines[i])
	lang := strings.TrimSpace(strings.TrimPrefix(first, "```"))
	start := i
	i++
	for i < len(lines) {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
			i++
			return Block{Kind: KindCode, Lang: lang, Text: strings.Join(lines[start:i], "\n"), Settled: true}, i
		}
		i++
	}
	// The fence never closed, so it can still grow.
	return Block{Kind: KindCode, Lang: lang, Text: strings.Join(lines[start:i], "\n"), Settled: false}, i
}

// classify maps a block's first line onto its kind.
func classify(first string) Kind {
	t := strings.TrimSpace(first)
	switch {
	case strings.HasPrefix(t, "#"):
		return KindHeading
	case strings.HasPrefix(t, ">"):
		return KindQuote
	case isThematic(t):
		return KindThematic
	case isListItem(t):
		return KindList
	default:
		return KindParagraph
	}
}

// isThematic reports a horizontal rule line.
func isThematic(t string) bool {
	return t == "---" || t == "***" || t == "___"
}

// isListItem reports a bullet or ordered list marker.
func isListItem(t string) bool {
	if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "+ ") {
		return true
	}
	for k := 0; k < len(t); k++ {
		if t[k] < '0' || t[k] > '9' {
			return k > 0 && k+1 < len(t) && t[k] == '.' && t[k+1] == ' '
		}
	}
	return false
}
