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

// newSearchState 持有一份查询与它的高亮。传了 query 时，它就是调用方自己的字段
// 在首次显示那一刻拿着的值：状态从那里起步，而不是建好之后再写进去——视图不许
// 写信号。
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
	// 新查询要在它那份新列表的顶端起算；results 是靠高亮去给行着色的，所以高亮
	// 不能从上一份列表一路带过来。
	ui.Watch(st.q.Get, func(string, string) { st.hi.Set(0) })
	return st
}

// searchText 持有查询；关闭时把查询与高亮一并清掉。
func searchText(open *ui.Signal[bool]) *ui.Signal[string] {
	return newSearchState(open, nil).q
}

// suggest 在一颗聚焦的调用方字段下面弹出结果。它交回的是 open 信号，它跟着宿主的
// 标志走，所以「靠敲字来开列表」的调用方从这支信号里取数：面板骑在它上面，而不是
// 每帧查一次——视图现在只跑一趟。query 是一支绑定，所以调用方字段里的内容能直达
// 列表，不需要调用方自己重建。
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
	// Escape 挂在调用方的字段上，那字段比面板活得久，所以它在这里只接一次，
	// 而不是每显示一次再接一遍。
	field.OnShortcut(0, ui.KeyEscape, func() {
		if !openSig.Peek() {
			return
		}
		openSig.Set(false)
		root.SetChanged()
	})
	// 按键也交给调用方的字段：面板里的行自己不吃焦点，而且只在列表显示时才动作，
	// 所以列表没开的时候回车仍旧去提交消息，而不是选中谁。
	st.keys(field, openSig.Peek, func(q string) []int {
		return hits(q, n, name, func(int) string { return "" }, nil)
	}, choose)
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			ui.AttachTo(field, ui.Placement{Side: ui.SideBottom, Offset: t.Space(1)}, func(ui.Element) {
				// KeepFocus：点一行会选中它，并把插入符留在调用方的字段里，
				// 列表关掉之后还能接着敲。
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

// hits 按 q 从 n 条文案里筛，次序就是 fuzzy 排出来的次序。它每次调用都重新走一遍
// 标签，因为绑定的文字会在它底下变。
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

// keyField 是「列表显示时承着输入的那样东西」：一颗普通元素，或一颗文本输入框——
// 后者的 Element 自带 OnKey。
type keyField interface {
	OnKey(func(ui.KeyEvent) bool) ui.Element
}

// keys 把列表接到那颗承着输入的字段上，因为行自己不吃焦点：上/下挪高亮，回车选中。
// live 说列表在不在显示，不在显示时字段自己的按键照旧走。它每颗字段只落定一次，
// 而不是每显示一次再接一遍——处理器是成链的，接第二遍就会步进两次。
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

// results 画出与查询匹配的那些行；按键归字段管。
func results(st *searchState, n int, label, group, glyph func(i int) string, choose func(i int), empty string, bonus func(i int) float64) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 只有查询决定哪些行存在，所以列表骑在查询上；高亮则通过一支绑定去给它
	// 做出来的行着色。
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
