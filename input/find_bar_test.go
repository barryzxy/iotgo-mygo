package input

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFindBar(t *testing.T) {
	open, query, current := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(0)
	hay := "banana"
	tt := ui.NewTester(func() {
		// The app counts matches for the query it is handed, exactly as it would
		// for a real document behind the bar.
		FindBar(open, query, func() int { return strings.Count(hay, query.Get()) }, current, FindBarOptions{})
	}, 420, 120)
	if _, ok := tt.Find("Done"); ok {
		t.Fatal("a closed FindBar painted a Done button")
	}
	open.Set(true)
	tt.Frame()
	tt.Type("na") // two matches
	tt.Frame()
	if current.Peek() != 0 {
		t.Fatalf("query %q current %d", query.Peek(), current.Peek())
	}
	find(t, tt, "1 of 2")
	if err := tt.Click("Next match"); err != nil {
		t.Fatal(err)
	}
	if current.Peek() != 1 {
		t.Fatalf("current %d after Next", current.Peek())
	}
	find(t, tt, "2 of 2")
	tt.Click("Next match") // wraps back to the first match
	if current.Peek() != 0 {
		t.Fatalf("current %d after wrapping", current.Peek())
	}
	tt.Click("Previous match")
	if current.Peek() != 1 {
		t.Fatalf("current %d after going back", current.Peek())
	}
	tt.Click("Done")
	tt.Frame()
	if open.Peek() {
		t.Fatal("Done did not close the bar")
	}
	if _, ok := tt.Find("Done"); ok {
		t.Fatal("the bar kept its buttons after it closed")
	}
}

func TestFindBarNoMatches(t *testing.T) {
	open, query, current := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	hay := "banana"
	tt := ui.NewTester(func() {
		FindBar(open, query, func() int { return strings.Count(hay, query.Get()) }, current, FindBarOptions{})
	}, 420, 120)
	tt.Frame()
	// Nothing is asked for, so nothing is counted, even though an empty string
	// stands inside every text.
	if tt.HasText("No matches") || tt.HasText("1 of 7") {
		t.Fatalf("texts %q with an empty query", tt.Texts())
	}
	query.Set("zz")
	tt.Frame()
	if !tt.HasText("No matches") {
		t.Fatalf("texts %q with nothing found", tt.Texts())
	}
	if err := tt.Click("Next match"); err != nil {
		t.Fatal(err)
	}
	if current.Peek() != 0 {
		t.Fatalf("current %d stepped through no matches", current.Peek())
	}
	query.Set("na")
	tt.Frame()
	find(t, tt, "1 of 2")
	if current.Peek() != 0 {
		t.Fatalf("current %d after a new query", current.Peek())
	}
}

func TestFindBarNilPanics(t *testing.T) {
	panics(t, "FindBar with nil query", func() {
		tt := ui.NewTester(func() {
			FindBar(ui.NewSignal(true), nil, func() int { return 0 }, ui.NewSignal(0), FindBarOptions{})
		}, 200, 80)
		tt.Frame()
	})
}
