package finance

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Payee is one saved payee; Detail is an account hint.
type Payee struct{ Name, Detail string }

// PayeesOptions word the card.
type PayeesOptions struct{ Title, Placeholder, Empty string }

// Payees filters saved payees and picks one; cue Select.
func Payees(payees []Payee, query *string, selected *int, o PayeesOptions) ui.Element {
	c := ui.Current()
	if len(payees) == 0 || query == nil || selected == nil || *selected < -1 || *selected >= len(payees) {
		panic("finance: Payees needs payees, a query and a selection")
	}
	for i, p := range payees {
		if p.Name == "" || slices.IndexFunc(payees, func(x Payee) bool { return x.Name == p.Name }) != i {
			panic(fmt.Sprintf("finance: Payees name %q must be unique and not empty", p.Name))
		}
	}
	def(&o.Title, "Payees")
	def(&o.Placeholder, "Search payees")
	def(&o.Empty, "No payees match")
	t := ui.Untrack(c.Theme)
	// 1.0 的视图只装配一次，宿主的 *string / *int 写进去再没人读：查询词与选中项各
	// 走一条镜像信号，界面读信号、ptr 交给宿主，选中后再写回 *selected。
	q := ptrString(query)
	sel := ptrInt(selected)
	// 记日志要的是「每敲一个字一行」，挂在信号上比挂在 OnChange 上稳：无论谁改查询词
	// 都会经过这里，也不会和镜像写回抢顺序。
	ui.Watch(q.Get, func(v, _ string) { kit.Log("Payees", "query", "runes", utf8.RuneCountInString(v)) })
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(strconv.Itoa(len(payees)), s.Palette.TextMuted) })
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2), 0, t.Space(2))).Children(func() {
			ui.SearchField(q).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1))
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5))).FocusGroup(ui.Vertical).Role(ui.RoleList)
		list.Children(func() {
			// 过滤跟着查询词走：DynamicOn 让整张列表随输入重排，命中的行也重新认一次
			// 高亮范围，空态则在该出现时出现。
			ui.DynamicOn(q.Get, func(text string) {
				term := strings.TrimSpace(text)
				hits := 0
				for i, p := range payees {
					lo, hi := kit.IndexFold(p.Name, term)
					if term != "" && lo < 0 {
						continue
					}

					row := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(func() bool { return sel.Get() == i })).Key(p.Name)
					rowHot := kit.Hover(row)

					kit.Stagger(list, row, hits)
					hits++
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(sel.Get() == i))
					}, ui.Snappy).Get))
					row.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
							display.Avatar(p.Name, nil)
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
								ui.Spans(kit.Marked(t, p.Name, lo, hi)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
								if p.Detail != "" {
									kit.Muted(p.Detail).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
								}
							})
							// 勾是「这一行被选中」，不是入场：钉在属性上，选中换行时淡入淡出。
							ui.Icon(icon.Must("circle-check")).Style(s.Width(18), s.Height(18)).Style(
								s.NoShrink(true), s.TextColor(s.Palette.Accent),
								s.Opacity(ui.AnimateTo(func() float32 { return unit(sel.Get() == i) }, ui.Snappy).Get),
							)
						})
					})
					row.OnClick(func() {
						if sel.Peek() != i {
							sel.Set(i)
							sound.Play(sound.Select)
							kit.Log("Payees", "selected", "index", i)
						}
					})
				}
				if hits == 0 {
					ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4)), kit.Enter).
						Children(func() {
							ui.Icon(icon.Must("search-x")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
							kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
						})
				}
			})
		})
	})
	return root
}
