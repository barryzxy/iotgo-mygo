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
	t := ui.Untrack(c.Theme)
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
	// The keys go to the caller's field too: the panel's rows take no focus,
	// and they only act while the list shows, so Enter still submits a message
	// with no one to mention.
	st.keys(field, openSig.Peek, func(q string) []int {
		return hits(q, n, name, func(int) string { return "" }, nil)
	}, choose)
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			ui.AttachTo(field, ui.Placement{Side: ui.SideBottom, Offset: t.Space(1)}, func(ui.Element) {
				// KeepFocus: a press on a row picks it and leaves the caret in
				// the caller's field, which keeps typing after the list closes.
				panel := ui.Column().KeepFocus().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Role(ui.RoleList).Label(label)
				panel.OnPressOutside(func() {
					openSig.Set(false)
					root.SetChanged()
				})
				// 行必须是 panel 的孩子：散写在同一层里，它们落在 panel 的框外，
				// 面板按框判「按在外面」，一点行就先把自己关掉。
				kit.Arrive(panel, s.Transform{Y: -t.Space(1)}, 0).Children(func() {
					results(st, n, name, func(int) string { return "" }, glyph, choose, empty, nil)
				})
			})
		})
	})
	_ = c
	return openSig
}

// hits filters n labels by q, in the order fuzzy ranks them. It walks the
// labels afresh each call, as a binding's text moves under it.
func hits(q string, n int, label, group func(i int) string, bonus func(i int) float64) []int {
	items := make([]fuzzy.Item, n)
	for i := range n {
		b := 0.0
		if bonus != nil {
			b = bonus(i)
		}
		items[i] = fuzzy.Item{Text: label(i), Group: group(i), Bonus: b}
	}
	found := fuzzy.Search(items, strings.TrimSpace(q))
	matches := make([]int, len(found))
	for k, h := range found {
		matches[k] = h.Index
	}
	return matches
}

// keyField is what holds the typing while a list shows: a plain element, or a
// text input, whose Element carries OnKey.
type keyField interface {
	OnKey(func(ui.KeyEvent) bool) ui.Element
}

// keys wires the list to the field that keeps the typing, as the rows
// take no focus of their own: Up and Down move the highlight, Enter picks
// it. live says whether the list shows, so while it does not the field's
// own keys pass on. It lands once per field rather than per showing:
// handlers chain, and a second wiring would step twice.
func (st *searchState) keys(field keyField, live func() bool, find func(q string) []int, choose func(i int)) {
	field.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || live != nil && !live() {
			return false
		}
		switch k.Key {
		case ui.KeyDown:
			st.hi.Set(min(st.hi.Peek()+1, max(0, len(find(st.q.Peek()))-1)))
		case ui.KeyUp:
			st.hi.Set(max(st.hi.Peek()-1, 0))
		case ui.KeyEnter:
			matches := find(st.q.Peek())
			if len(matches) == 0 {
				return false
			}
			choose(matches[max(0, min(st.hi.Peek(), len(matches)-1))])
		default:
			return false
		}
		return true
	})
}

// results draws the rows matching the query; the keys belong to the field.
func results(st *searchState, n int, label, group, glyph func(i int) string, choose func(i int), empty string, bonus func(i int) float64) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// Only the query picks which rows exist, so the list rides it; the
	// highlight colours the rows it made through a binding.
	ui.DynamicOn(st.q.Get, func(q string) {
		matches := hits(q, n, label, group, bonus)
		if len(matches) == 0 {
			kit.Muted(empty).Style(s.Padding(t.Space(3)), kit.Enter).Key("empty")
			return
		}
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
				// 高亮换行时把那一行滚进视野。装配时只读一次 hi 是不够的：方向键
				// 连按十几下，视野一直停在顶上，最后那条就永远看不见。行只在换查询
				// 时重建，这里的监听跟着那一轮一起收，不会攒下旧行。
				ui.Watch(st.hi.Get, func(v, was int) {
					if v == was || len(rows) == 0 {
						return
					}
					rows[max(0, min(v, len(rows)-1))].ScrollIntoView(ui.ScrollIntoViewOptions{})
				})
			})
		})
	})
}
