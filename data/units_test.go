package data

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMove(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	for _, tc := range []struct {
		rows []int
		to   int
		want []string
	}{
		{[]int{1}, 0, []string{"b", "a", "c", "d"}},
		{[]int{0}, 4, []string{"b", "c", "d", "a"}},
		{[]int{0, 2}, 4, []string{"b", "d", "a", "c"}},
		{[]int{3}, 1, []string{"a", "d", "b", "c"}},
	} {
		if got := move(items, tc.rows, tc.to); !slices.Equal(got, tc.want) {
			t.Errorf("move %v to %d: %v, want %v", tc.rows, tc.to, got, tc.want)
		}
	}
}

func TestLetters(t *testing.T) {
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 27: "AB", 701: "ZZ", 702: "AAA"} {
		if got := letters(i); got != want {
			t.Errorf("letters(%d) = %q, want %q", i, got, want)
		}
	}
}

func TestMarked(t *testing.T) {
	th := ui.LightTheme()
	spans := marked(th, "Go is not GOLANG", "go")
	var runs []string
	for _, s := range spans {
		runs = append(runs, s.Text)
	}
	// A span carries its look as style attributes in 1.0, which are not
	// compared, so the test reads the run boundaries the highlight cuts:
	// a matched word is its own run, and nothing else splits the text.
	if !slices.Equal(runs, []string{"Go", " is not ", "GO", "LANG"}) {
		t.Errorf("runs %q", runs)
	}
	if len(marked(th, "İstanbul straße", "STRASSE")) == 0 {
		t.Error("no spans for unicode text")
	}
}
