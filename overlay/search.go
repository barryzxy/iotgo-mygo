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

// newSearchState holds a 查询 and its 高亮. 查询, when Given, is what the。
// 调用方's own 字段 holds at the first 显示: the state starts there 而非。
// 说明：than being written to after it exists, since a view may not write signals。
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
	// 说明：A new query starts at the top of its fresh list; results reads the。
	// 高亮 to 颜色 行, so it must not ride along from the last one。
	ui.Watch(st.q.Get, func(string, string) { st.hi.Set(0) })
	return st
}

// searchText holds the 查询; closing 清除 it and 高亮。
func searchText(open *ui.Signal[bool]) *ui.Signal[string] {
	return newSearchState(open, nil).q
}

// suggest pops results under a focused 调用方 字段. It hands back the open。
// signal, which tracks 宿主's flag, so a caller that opens on typing cues。
// from it: 面板 rides that signal instead of a per-frame check, as the。
// view now 只跑一趟. query is a 绑定, so what the caller's field holds。
// reaches the 列表 无需 the 调用方 rebuilding it。
func suggest(root, field ui.Element, label string, query func() string, n int, name, glyph func(i int) string, open *bool, choose func(i int), empty string) *ui.Signal[bool] {
	if open == nil {
		return nil
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	openSig := hostOpen(root, open)
	st := newSearchState(openSig, query)
	if query != nil {
		// 宿主交来的 query 未必是绑定：它常常就是「回来读我那个字段」。视图只装配
		// 一轮，直接 Watch 它，读数里一个信号都没有，登记那一趟跑完就再不复发——字段里
		// 后续敲进的字再也传不进列表。先经 kit.Mirror 每 tick 现问一次，再接进状态。
		seen := kit.Mirror(query)
		ui.Watch(seen.Get, func(v, _ string) {
			if v != st.q.Peek() {
				st.q.Set(v)
			}
		})
	}
	// Escape belongs to the caller's field, which outlives 面板, so it is。
	// wired once here 而非 than on 每 显示。
	field.OnShortcut(0, ui.KeyEscape, func() {
		if !openSig.Peek() {
			return
		}
		openSig.Set(false)
		root.SetChanged()
	})
	// The keys go to the caller's field too: 面板's rows take no focus,。
	// 说明：and they only act while the list shows, so Enter still submits a message。
	// with no one to 提及。
	st.keys(field, openSig.Peek, func(q string) []int {
		return hits(q, n, name, func(int) string { return "" }, nil)
	}, choose)
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			ui.AttachTo(field, ui.Placement{Side: ui.SideBottom, Offset: t.Space(1)}, func(ui.Element) {
				// KeepFocus: a press on a 行 选择 it and leaves the 插入符 in。
				// 说明：the caller's field, which keeps typing after the list closes。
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

// hits 筛选 n 文案 by q, in the order 模糊 排序 them. It walks the。
// labels afresh each call, as a 绑定's text moves under it。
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

// keyField is what holds the 输入 while a 列表 shows: a plain element, or a。
// 说明：text input, whose Element carries OnKey。
type keyField interface {
	OnKey(func(ui.KeyEvent) bool) ui.Element
}

// keys wires the list to 字段 that keeps the typing, as the rows。
// 说明：take no focus of their own: Up and Down move the highlight, Enter picks。
// it. live says whether the list shows, so while it does not 字段's。
// own keys 趟 on. It 落定 once per 字段 而非 than per 显示:。
// handlers 链, and a second 接线 would step 两次。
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

// results 绘制the rows matching the query; the keys belong to the field。
func results(st *searchState, n int, label, group, glyph func(i int) string, choose func(i int), empty string, bonus func(i int) float64) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 仅 the 查询 选择 which 行 exist, so the 列表 跟随 it; the。
	// highlight colours the rows it made through a 绑定。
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
