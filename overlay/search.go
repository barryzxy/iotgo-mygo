package overlay

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/fuzzy"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type searchState struct {
	q  *ui.Signal[string]
	hi *ui.Signal[int]
}

// newSearchState holds a query and its highlight. query, when given, is what the
// caller's own field holds at the first showing: the state starts there rather
// than being written to after it exists, since a view may not write signals.
func newSearchState(open *ui.Signal[bool], query func() string) *searchState {
	seed := ""
	if query != nil {
		seed = query()
	}
	st := &searchState{
		q:  ui.NewSignal(seed),
		hi: ui.NewSignal(0),
	}
	ui.Watch(open.Get, func(v, was bool) {
		if was && !v {
			st.q.Set("")
			st.hi.Set(0)
		}
	})
	// A new query starts at the top of its fresh list; results reads the
	// highlight to colour rows, so it must not ride along from the last one.
	ui.Watch(st.q.Get, func(string, string) { st.hi.Set(0) })
	return st
}

// searchText holds the query; closing clears it and highlight.
func searchText(open *ui.Signal[bool]) *ui.Signal[string] {
	return newSearchState(open, nil).q
}

// suggest pops results under a focused caller field. It hands back the open
// signal, which tracks the host's flag, so a caller that opens on typing cues
// from it: the panel rides that signal instead of a per-frame check, as the
// view now runs once. query is a binding, so what the caller's field holds
// reaches the list without the caller rebuilding it.
func suggest(root, field ui.Element, label string, query func() string, n int, name, glyph func(i int) string, open *bool, choose func(i int), empty string) *ui.Signal[bool] {
	if open == nil {
		return nil
	}
	c := ui.Current()
	t := c.Theme()
	openSig := hostOpen(root, open)
	st := newSearchState(openSig, query)
	if query != nil {
		ui.Watch(query, func(v, _ string) {
			if v != st.q.Peek() {
				st.q.Set(v)
			}
		})
	}
	// Escape belongs to the caller's field, which outlives the panel, so it is
	// wired once here rather than on every showing.
	field.OnShortcut(0, ui.KeyEscape, func() {
		if !openSig.Peek() {
			return
		}
		openSig.Set(false)
		root.SetChanged()
	})
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			ui.AttachTo(field, ui.Placement{Side: ui.SideBottom, Offset: t.Space(1)}, func(ui.Element) {
				panel := ui.Column().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleList).Label(label)
				kit.Arrive(panel, s.Transform{Y: -t.Space(1)}, 0)
				search := ui.TextInputBase(st.q)
				search.Label(label).Style(s.Width(s.Fill))
				panel.OnPressOutside(func() {
					openSig.Set(false)
					root.SetChanged()
				})
				results(root, search, st, n, name, func(int) string { return "" }, glyph, choose, empty, nil)
			})
		})
	})
	_ = c
	return openSig
}

// results filters n labels by query; keys move the highlight.
func results(root ui.Element, field *ui.TextInputElement, st *searchState, n int, label, group, glyph func(i int) string, choose func(i int), empty string, bonus func(i int) float64) {
	c := ui.Current()
	t := c.Theme()
	lookup := func(q string) []int {
		items := make([]fuzzy.Item, n)
		for i := range n {
			b := 0.0
			if bonus != nil {
				b = bonus(i)
			}
			items[i] = fuzzy.Item{Text: label(i), Group: group(i), Bonus: b}
		}
		hits := fuzzy.Search(items, strings.TrimSpace(q))
		matches := make([]int, len(hits))
		for k, h := range hits {
			matches[k] = h.Index
		}
		return matches
	}
	// Keys belong to the caller's field, which outlives any one list, so they
	// are wired once and look the matches up when they run.
	field.OnShortcut(0, ui.KeyDown, func() {
		st.hi.Set(min(st.hi.Peek()+1, max(0, len(lookup(st.q.Peek()))-1)))
	})
	field.OnShortcut(0, ui.KeyUp, func() {
		st.hi.Set(max(st.hi.Peek()-1, 0))
	})
	field.OnSubmit(func() {
		matches := lookup(st.q.Peek())
		if len(matches) == 0 {
			return
		}
		choose(matches[max(0, min(st.hi.Peek(), len(matches)-1))])
	})
	// Only the query picks which rows exist, so the list rides it; the
	// highlight colours the rows it made through a binding.
	ui.DynamicOn(st.q.Get, func(q string) {
		matches := lookup(q)
		if len(matches) == 0 {
			kit.Muted(empty).Style(s.Padding(t.Space(3)), kit.Enter).Key("empty")
			return
		}
		hi := max(0, min(st.hi.Peek(), len(matches)-1))
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(90))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				rows := make([]ui.Element, len(matches))
				last := ""
				for k, i := range matches {
					if g := group(i); g != last {
						kit.Muted(g).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(2), t.Space(2), t.Space(1), t.Space(2))).Key("group " + g)
						last = g
					}
					b := kit.Press(ui.ButtonBase().Label(label(i)).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).Key(i)
					b.OnHover(func(in bool) {
						if in {
							st.hi.Set(k)
						}
					})
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12 * unit(k == st.hi.Get())) }, ui.Snappy).Get)).
						Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
								if glyph != nil && glyph(i) != "" {
									ui.Icon(icon.Must(glyph(i))).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
								}
								ui.Text(label(i)).Style(s.Grow(1), s.SingleLine(true))
							})
						})
					b.OnClick(func() { choose(i) })
					rows[k] = b
				}
				rows[hi].ScrollIntoView(ui.ScrollIntoViewOptions{})
			})
		})
	})
}
