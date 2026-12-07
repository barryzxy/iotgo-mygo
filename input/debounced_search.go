package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DebouncedSearchOptions tune a DebouncedSearch.
type DebouncedSearchOptions struct {
	// Placeholder and Searching are copy; Delay defaults to 300 ms.
	Placeholder, Searching string
	Delay                  time.Duration
}

// DebouncedSearch reports a query after a pause.
func DebouncedSearch(label string, query, reported *string, o DebouncedSearchOptions) ui.Element {
	c := ui.Current()
	if query == nil || reported == nil {
		panic("input: DebouncedSearch needs query and reported values")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.Searching == "" {
		o.Searching = "Searching"
	}
	if o.Delay == 0 {
		o.Delay = 300 * time.Millisecond
	}
	if o.Delay < 0 {
		panic("input: DebouncedSearch delay must be positive")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() bool { return false })
	due := ui.Local(root, "due", func() time.Time { return time.Time{} })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(query).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		if changed(root, in) {
			*pending = true
			*due = c.Now().Add(o.Delay)
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(o.Delay)
		}
		if *pending && !c.Now().Before(*due) {
			*pending = false
			if *reported != *query {
				*reported = *query
				root.SetChanged()
				kit.Log("DebouncedSearch", "reported", "count", len([]rune(*reported)))
			}
		} else if *pending {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
			c.After(due.Sub(c.Now()))
		}
		if *pending {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Searching).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
		}
	})
}
