package code

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolSearchOptions word the field, the empty state and the count.
type SymbolSearchOptions struct {
	Placeholder, Empty string
	// Count words the tally, "%d" taking shown then total.
	Count string
	// Line words a line, "%d" taking the number.
	Line string
}

// SymbolSearch filters symbols as typed, marking the match; cue Select.
func SymbolSearch(label string, symbols []Symbol, query *string, chosen *int, o SymbolSearchOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || len(symbols) == 0 || query == nil || chosen == nil || *chosen < -1 || *chosen >= len(symbols) {
		panic(fmt.Sprintf("code: SymbolSearch %q needs symbols, a query and a choice or -1", label))
	}
	for _, s := range symbols {
		if s.Kind >= symbolKindCount || s.Name == "" || s.Line < 1 {
			panic(fmt.Sprintf("code: SymbolSearch %q needs a kind, a name and a line in every symbol", label))
		}
	}
	def(&o.Placeholder, "Search symbols")
	def(&o.Empty, "No symbols match")
	def(&o.Count, "%d of %d")
	def(&o.Line, ":%d")
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	// 查询与选中都归宿主：live 把宿主指针搬成信号，输入与点击各写一遍。
	q := live(func() string { return strings.TrimSpace(*query) })
	sel := live(func() int { return *chosen })
	// 命中集按查询算一次，清单与计数读同一份，免得两处各过滤一遍。
	matches := ui.NewMemoFunc(func() []int {
		text := q.Get()
		idx := make([]int, 0, len(symbols))
		for i, sym := range symbols {
			if lo, _ := kit.IndexFold(sym.Name, text); text == "" || lo >= 0 {
				idx = append(idx, i)
			}
		}
		return idx
	}, slices.Equal)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			field = input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder}).Style(style.Grow(1))
		})
		ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			// 清单随查询重建：键就是查询本身，选中只改样式，读信号即可。
			ui.DynamicOn(q.Get, func(text string) {
				seen := map[string]int{}
				// 键就是查询：重建时命中集只需此刻的值，不必再订阅一次。
				for k, i := range matches.Peek() {
					sym := symbols[i]
					lo, hi := kit.IndexFold(sym.Name, text)
					on := func() bool { return sel.Get() == i }
					b := kit.Press(ui.ButtonBase().Label(sym.Name).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(1.25), t.Space(2)), style.Radius(t.Radius)).Checked(on)).Key(ident(seen, fmt.Sprintf("%d %q %d", sym.Kind, sym.Name, sym.Line)))
					bHot := kit.Hover(b)

					kit.Stagger(root, b, k)
					b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(style.Palette.Accent.Alpha(0.12), unit(on()))
					}, ui.Snappy).Get))
					b.Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
							kindBadge(sym.Kind)
							ui.Spans(kit.Marked(t, sym.Name, lo, hi)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
							kit.Muted(fmt.Sprintf(o.Line, sym.Line)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.NoShrink(true))
						})
					})
					b.OnClick(func() {
						if on() {
							return
						}
						*chosen = i
						sel.Set(i)
						sound.Play(sound.Select)
						kit.Log("SymbolSearch", "selected", "index", i)
					})
				}
				if len(matches.Peek()) == 0 {
					// 空态从下往上浮进来：1.0 的过渡是 s.Enter 属性，随样式一次装配。
					ui.Column().Key("empty").Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(4)), kit.Enter).Children(func() {
						ui.Icon(icon.Must("search-x")).Style(style.Width(20), style.Height(20)).Style(style.TextColor(style.Palette.TextMuted))
						kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.85)))
					})
				}
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(1.5), t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Count, len(matches.Get()), len(symbols)) }).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
		})
	})
	return root, field
}
