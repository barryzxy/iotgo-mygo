package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FindBarOptions are the strings a FindBar draws; empty fields fall back to
// the English defaults, mirroring ui.FindBar. The library does not translate,
// so a host passes T() output here and the bar reads in the window's language.
type FindBarOptions struct {
	// Placeholder is the query field's empty text (caller copy).
	Placeholder string
	// Prev, Next and Done label the steppers and the close button.
	Prev, Next, Done string
	// Of joins position and total in the counter, as "3 of 12".
	Of string
	// NoMatches shows when a non-empty query finds nothing (caller copy).
	NoMatches string
}

// FindBar is the styled sibling of ui.FindBar: while open is true it draws a query
// field, a match counter and previous/next/done buttons; when open is false it
// paints nothing. The app owns the search: matches counts the matches of query,
// which the bar follows, and the bar steps current, from 0, among them. Enter
// steps to the next match, Shift+Enter to the previous, Escape closes. Changed
// reports a match switch or a new query, so the app can
// recount and scroll the shown match into view — the same split
// ui.FindBar uses.
//
// Usage:
//
//	found := ui.NewMemo(func() []int { return find(doc.Get(), query.Get()) })
//	input.FindBar(finding, query, func() int { return len(found.Get()) }, match)
func FindBar(open *ui.Signal[bool], query *ui.Signal[string], matches func() int, current *ui.Signal[int], o FindBarOptions) ui.Element {
	c := ui.Current()
	if open == nil || query == nil || current == nil {
		panic("input: FindBar needs open, query and current")
	}
	if matches == nil {
		panic("input: FindBar needs a way to count matches")
	}
	opt := o
	if opt.Placeholder == "" {
		opt.Placeholder = "Find"
	}
	if opt.Prev == "" {
		opt.Prev = "Previous match"
	}
	if opt.Next == "" {
		opt.Next = "Next match"
	}
	if opt.Done == "" {
		opt.Done = "Done"
	}
	if opt.Of == "" {
		opt.Of = "of"
	}
	if opt.NoMatches == "" {
		opt.NoMatches = "No matches"
	}
	t := c.Theme()
	// The bar comes and goes with open, which a view that runs once cannot decide
	// by itself: the branch reads the signal, as ui.FindBar does.
	root := ui.Box()
	count := ui.NewMemo(matches)
	// step moves current by delta, wrapping at both ends like the native bar, and
	// only reports a change when it actually lands on a different match.
	step := func(delta int) {
		n := count.Peek()
		if n <= 0 {
			return
		}
		next := (current.Peek() + delta + n) % n
		if next != current.Peek() {
			current.Set(next)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		ui.Show(open, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Padding(theme.InsetChip.Pad()))
			// current stays a match as the app recounts.
			ui.Watch(func() [2]int { return [2]int{count.Get(), current.Get()} }, func(now, was [2]int) {
				if n, i := now[0], now[1]; (i >= n && i > 0) || (i < 0 && n > 0) {
					current.Set(max(0, min(i, n-1)))
				}
			})
			bar.Label("Find").Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				field := ui.TextInputBase(query)
				field.Placeholder(opt.Placeholder)
				field.Style(s.Grow(1), s.Basis(0), s.Padding(0, t.Space(1)))
				field.Label(opt.Placeholder)
				field.AutoFocus()
				field.OnTextKey(func(k ui.TextKey) bool {
					switch k.Key {
					case ui.KeyEnter:
						if k.Mods&ui.Shift != 0 {
							step(-1)
						} else {
							step(1)
						}
						return true
					case ui.KeyEscape:
						open.Set(false)
						root.SetChanged()
						return true
					}
					return false
				})
				wireChanged(root, field, func() {
					// A new query restarts at the first match, which the bar recounts.
					current.Set(0)
				})
				// The counter is a binding over the count and the shown match: read
				// once as the row was made, it would freeze at the first query. An
				// empty query has found nothing, and says nothing, as ui.FindBar.
				kit.Muted(func() string {
					n := count.Get()
					switch {
					case query.Get() == "":
						return ""
					case n == 0:
						return opt.NoMatches
					}
					return strconv.Itoa(current.Get()+1) + " " + opt.Of + " " + strconv.Itoa(n)
				}).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				prev := findStepper(opt.Prev, "chevron-up", func() bool { return count.Get() == 0 })
				kit.Click(prev, sound.Tap, func() {
					step(-1)
				})
				next := findStepper(opt.Next, "chevron-down", func() bool { return count.Get() == 0 })
				kit.Click(next, sound.Tap, func() {
					step(1)
				})
				done := findStepper(opt.Done, "x", func() bool { return false })
				kit.Click(done, sound.Close, func() {
					open.Set(false)
					root.SetChanged()
				})
			})
		})
	})
}

// findStepper is one of a FindBar's square icon buttons. Off disables it without
// removing it, so the row never jitters as matches come and go.
func findStepper(label, glyph string, off func() bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted)).Disabled(off))
	b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	return b
}
