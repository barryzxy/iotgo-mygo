package overlay

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"

	"github.com/barryzxy/iotgo-mygo/fuzzy"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// searchText holds the query; closing clears it and highlight.
func searchText(root ui.Element, open bool) *string {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	q := ui.Local(root, "query", func() string { return "" })
	if !open {
		*q = ""
		forget(root)
	}
	return q
}

// forget moves the highlight back to the first match.
func forget(root ui.Element) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	*ui.Local(root, "hi", func() int { return 0 }) = 0
}

// suggest pops results under a focused caller field.
func suggest(root, field ui.Element, label, query string, n int, name, glyph func(i int) string, open *bool, choose func(i int), empty string) {
	c := ui.Current()
	if !*open {
		forget(root)
		return
	}
	t := c.Theme()
	ui.Overlay(func() {
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
		panel := ui.Column().AttachTo(field, s.AnchorBottomLeft, s.AnchorTopLeft).KeepFocus().Style(s.Margin(t.Space(1), 0, 0, 0), s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleList).Label(label)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Y: -t.Space(1)}, 0).Children(func() {
			results(root, field, query, n, name, func(int) string { return "" }, glyph, choose, empty, nil)
		})
		// TODO(mygo 1.0): PressedOutside() is gone: run the code in .OnPressOutside(func() { … })
		if panel.PressedOutside() || field.Shortcut(0, ui.KeyEscape) {
			*open = false
			root.SetChanged()
		}
	})
}

// results filters n labels by query; keys move the highlight.
func results(root, field ui.Element, query string, n int, label, group, glyph func(i int) string, choose func(i int), empty string, bonus func(i int) float64) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	hi := ui.Local(root, "hi", func() int { return 0 })
	pointed := ui.Local(root, "pointed", func() int { return -1 })
	seen := ui.Local(root, "seen", func() string { return query })
	reveal := query != *seen
	if reveal {
		*hi, *seen = 0, query
	}
	items := make([]fuzzy.Item, n)
	for i := range n {
		b := 0.0
		if bonus != nil {
			b = bonus(i)
		}
		items[i] = fuzzy.Item{Text: label(i), Group: group(i), Bonus: b}
	}
	hits := fuzzy.Search(items, strings.TrimSpace(query))
	matches := make([]int, len(hits))
	for k, h := range hits {
		matches[k] = h.Index
	}
	*hi = max(0, min(*hi, len(matches)-1))
	switch {
	case field.Shortcut(0, ui.KeyDown):
		*hi, reveal = min(*hi+1, len(matches)-1), true
	case field.Shortcut(0, ui.KeyUp):
		*hi, reveal = max(*hi-1, 0), true
	case field.Submitted() && len(matches) > 0:
		choose(matches[*hi])
		return
	}
	if len(matches) == 0 {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Muted(c.Key("empty"), empty).Style(s.Padding(t.Space(3))).Transition(kit.Enter)
		return
	}
	// TODO(mygo 1.0): .MaxHeight(t.Space(90)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(90))).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			// Rows first: the highlight settles before any is drawn.
			rows := make([]ui.Element, len(matches))
			now, last := -1, ""
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for k, i := range matches {
				if g := group(i); g != last {
					c.Key("group " + g)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(g).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(2), t.Space(2), t.Space(1), t.Space(2)))
					last = g
				}
				c.Key(i)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				rows[k] = kit.Press(ui.ButtonBase().Label(label(i)).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
				if rows[k].Hovered() {
					if now = i; *pointed != i {
						*hi = k
					}
				}
			}
			*pointed = now
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for k, i := range matches {
				b := rows[k]
				b.Background(b.AnimateColor("bg", s.Palette.Accent.Alpha(0.12*unit(k == *hi)), ui.Snappy)).
					Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							if glyph != nil && glyph(i) != "" {
								ui.Icon(icon.Must(glyph(i))).Size(theme.IconSizePx, theme.IconSizePx)
							}
							ui.Text(label(i)).Style(s.Grow(1), s.SingleLine(true))
						})
					})
				if b.Clicked() {
					choose(i)
				}
			}
			if reveal {
				rows[*hi].ScrollIntoView()
			}
		})
	})
}
