package input

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFindBar(t *testing.T) {
	open, query, current, matches := false, "", 0, 0
	hay := "banana"
	tt := ui.NewTester(func(c *ui.Context) {
		// The app counts matches for the current query, exactly as it would for a
		// real document behind the bar.
		matches = strings.Count(hay, query)
		FindBar(c, &open, &query, matches, &current, FindBarOptions{})
	}, 420, 120)
	if _, ok := tt.Find("Done"); ok {
		t.Fatal("a closed FindBar painted a Done button")
	}
	open = true
	tt.Frame()
	tt.Type("na") // two matches
	tt.Frame()
	if matches != 2 || current != 0 {
		t.Fatalf("query %q matches %d current %d", query, matches, current)
	}
	find(t, tt, "1 of 2")
	if err := tt.Click("Next match"); err != nil {
		t.Fatal(err)
	}
	if current != 1 {
		t.Fatalf("current %d after Next", current)
	}
	tt.Click("Next match") // wraps back to the first match
	if current != 0 {
		t.Fatalf("current %d after wrapping", current)
	}
	tt.Click("Done")
	tt.Frame()
	if open {
		t.Fatal("Done did not close the bar")
	}
}

func TestFindBarNilPanics(t *testing.T) {
	panics(t, "FindBar with nil query", func() {
		tt := ui.NewTester(func(c *ui.Context) {
			FindBar(c, new(bool), nil, 0, new(int), FindBarOptions{})
		}, 200, 80)
		tt.Frame()
	})
}
