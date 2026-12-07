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
	pending := ui.NewSignal[bool](false)
	typed := ui.NewSignal[int](0)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_query := ptrString(query)
		in := ui.TextInput(sig_query)
		in.Placeholder(o.Placeholder)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, func() {
			pending.Set(true)
			typed.Set(typed.Peek() + 1)
		})
		// The pause is one timer that a Dynamic remakes on every keystroke, so
		// typing restarts it rather than waiting out the first arm; when the
		// branch goes its cleanup cancels the timer.
		ui.Dynamic(func() {
			if !pending.Get() {
				return
			}
			kit.Muted(o.Searching).Style(s.FontSize(t.Rem(0.85)))
			cancel := c.After(o.Delay, func() {
				if *reported != sig_query.Get() {
					*reported = sig_query.Get()
					root.SetChanged()
					kit.Log("DebouncedSearch", "reported", "count", len([]rune(*reported)))
				}
				pending.Set(false)
			})
			ui.OnCleanup(cancel)
		})
	})
}
