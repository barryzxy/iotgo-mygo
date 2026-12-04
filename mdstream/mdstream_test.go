package mdstream

import "testing"

// A blank line settles the paragraph before it.
func TestSegmentSplitsParagraphs(t *testing.T) {
	blocks := Segment("one\nstill one\n\ntwo")
	if len(blocks) != 2 {
		t.Fatalf("want 2 blocks, got %d", len(blocks))
	}
	if !blocks[0].Settled || blocks[1].Settled {
		t.Error("first settled, last still growing")
	}
}

// A lone trailing newline is a cursor, not a finalizer.
func TestTrailingNewlineUnsettled(t *testing.T) {
	blocks := Segment("hello\n")
	if len(blocks) != 1 || blocks[0].Settled {
		t.Fatal("trailing newline should leave block open")
	}
}

// A closed fence is one settled code block.
func TestFenceClosed(t *testing.T) {
	blocks := Segment("```\njson\nx\n```")
	if len(blocks) != 1 || blocks[0].Kind != KindCode || !blocks[0].Settled {
		t.Fatalf("bad code block: %+v", blocks)
	}
}

// An open fence stays unsettled until it closes.
func TestFenceOpen(t *testing.T) {
	blocks := Segment("```go\nfunc main() {")
	if len(blocks) != 1 || blocks[0].Settled {
		t.Fatal("open fence must not settle")
	}
	if blocks[0].Lang != "go" {
		t.Errorf("lang want go got %q", blocks[0].Lang)
	}
}

// Kinds come from each block's first line.
func TestClassifyKinds(t *testing.T) {
	got := Segment("# Title\n\n- a\n- b\n\n> quoted\n\n---")
	want := []Kind{KindHeading, KindList, KindQuote, KindThematic}
	if len(got) != len(want) {
		t.Fatalf("want %d blocks got %d", len(want), len(got))
	}
	for i, k := range want {
		if got[i].Kind != k {
			t.Errorf("block %d kind %v want %v", i, got[i].Kind, k)
		}
	}
}

// Settled blocks only ever grow as more text streams in.
func TestStreamSettledMonotonic(t *testing.T) {
	s := New()
	prev := 0
	for _, chunk := range []string{"a\n\nb", "\n\nc", "\n\nd"} {
		s.Write(chunk)
		n := 0
		for _, b := range s.Blocks() {
			if b.Settled {
				n++
			}
		}
		if n < prev {
			t.Fatalf("settled count shrank %d -> %d", prev, n)
		}
		prev = n
	}
	if prev == 0 {
		t.Error("expected some settled blocks")
	}
}
