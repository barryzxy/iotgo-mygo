package fuzzy

import "testing"

// Score rejects a rune that never appears in order.
func TestScoreNoMatch(t *testing.T) {
	if _, _, ok := Score("ab", "ba"); ok {
		t.Fatal("out-of-order runes should not match")
	}
	if _, _, ok := Score("abc", "ab"); ok {
		t.Fatal("query longer than text should not match")
	}
}

// Score matches case-insensitively and reports bounds.
func TestScoreSubsequence(t *testing.T) {
	score, bound, ok := Score("fb", "FooBar")
	if !ok || len(bound) != 2 || bound[0] != 0 || bound[1] != 3 {
		t.Fatalf("want bounds [0 3], got %v ok=%v", bound, ok)
	}
	if score <= 0 {
		t.Fatalf("expected positive score, got %f", score)
	}
}

// Consecutive runs beat the same letters spread apart.
func TestConsecutiveBeatsGap(t *testing.T) {
	close, _, _ := Score("save", "save file")
	far, _, _ := Score("save", "search and view edits")
	if close <= far {
		t.Fatalf("tight match %f should beat spread %f", close, far)
	}
}

// Word-start and camel matches beat mid-word hits.
func TestBoundaryBonus(t *testing.T) {
	lead, _, _ := Score("d", "Delete item")
	mid, _, _ := Score("d", "Round")
	if lead <= mid {
		t.Fatalf("boundary match %f should beat mid-word %f", lead, mid)
	}
}

// Search keeps input order when the query is blank.
func TestSearchEmptyKeepsOrder(t *testing.T) {
	items := []Item{{Text: "b", Bonus: 0}, {Text: "a", Bonus: 5}}
	hits := Search(items, "")
	if len(hits) != 2 || hits[0].Index != 0 || hits[1].Index != 1 {
		t.Fatalf("empty query must preserve order, got %+v", hits)
	}
}

// Search drops non-matches and ranks by score.
func TestSearchRanks(t *testing.T) {
	items := []Item{{Text: "Close Window"}, {Text: "Copy"}, {Text: "Compress"}}
	hits := Search(items, "co")
	if len(hits) != 3 {
		t.Fatalf("all three start with co, got %d", len(hits))
	}
	if hits[0].Score < hits[len(hits)-1].Score {
		t.Fatal("hits must be sorted by score descending")
	}
}

// Grouped results stay contiguous, led by the top hit.
func TestSearchGroupsStayTogether(t *testing.T) {
	items := []Item{
		{Text: "Alpha run", Group: "A"},
		{Text: "Beta run", Group: "B"},
		{Text: "run", Group: "A"},
	}
	hits := Search(items, "run")
	if len(hits) != 3 {
		t.Fatalf("all three match run, got %d", len(hits))
	}
	seen := map[string]bool{}
	last := ""
	for _, h := range hits {
		g := items[h.Index].Group
		if g != last && seen[g] {
			t.Fatalf("group %q split apart in %+v", g, hits)
		}
		seen[g], last = true, g
	}
}

// Bonus decays as newer picks push older ones back.
func TestRecencyDecay(t *testing.T) {
	r := NewRecency()
	r.Touch("x")
	first := r.Bonus("x")
	r.Touch("y")
	second := r.Bonus("x")
	if second >= first {
		t.Fatalf("bonus should decay: %f then %f", first, second)
	}
	if r.Bonus("never") != 0 {
		t.Fatal("untouched key has zero bonus")
	}
}
