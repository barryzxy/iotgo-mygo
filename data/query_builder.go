package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Query joins rules and groups by all, or Any.
type Query struct {
	Any    bool
	Rules  []Rule
	Groups []Query
}

// QueryBuilderOptions 用于配置 QueryBuilder。
type QueryBuilderOptions struct {
	All, Any, AddRule, AddGroup, RemoveGroup string
	// Rule part names; each takes the rule number.
	Field, Op, Value, Remove string
}

// QueryBuilder edits nested AND and OR groups.
func QueryBuilder(label string, fields, ops []string, q *Query, o QueryBuilderOptions) ui.Element {
	c := ui.Current()
	if label == "" || q == nil {
		panic(fmt.Sprintf("data: QueryBuilder %q needs a query", label))
	}
	var check func(g Query)
	check = func(g Query) {
		rules("QueryBuilder", label, fields, ops, g.Rules)
		for _, s := range g.Groups {
			check(s)
		}
	}
	check(*q)
	def(&o.All, "All")
	def(&o.Any, "Any")
	def(&o.AddRule, "Add rule")
	def(&o.AddGroup, "Add group")
	def(&o.RemoveGroup, "Remove group")
	def(&o.Field, "Field %d")
	def(&o.Op, "Operator %d")
	def(&o.Value, "Value %d")
	def(&o.Remove, "Remove rule %d")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	say := ruleCopy{o.Field, o.Op, o.Value, o.Remove}
	// Each rule and group is held by the query itself, so a structure change
	// makes the whole tree again: every row then points into the slices as
	// they stand. Edits write through those pointers without a rebuild.
	rev := ui.NewSignal(0)
	act := func(cue sound.Cue, event string, depth int) {
		rev.Set(rev.Peek() + 1)
		sound.Play(cue)
		kit.Log("QueryBuilder", event, "depth", depth)
	}
	var group func(g *Query, depth int, remove func())
	group = func(g *Query, depth int, remove func()) {
		box := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(theme.InsetCard.Pad()), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.
			Surface.Alpha(0.5*unit(depth > 0))))
		kit.Arrive(box, style.Transform{Y: t.Space(2)}, 0).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				for i, name := range []string{o.All, o.Any} {
					i := i
					// 药丸读的是 g.Any，而它住在普通字段里：把件自己的改动代号 rev 读进
					// 来，选中态与两路颜色才有可跟的依赖。原先这里套的是 AnimateColorTo，
					// 它的读数里一个信号都没有，首轮之后就再不跑——每装配一轮只是多挂
					// 一条死 Watch 和一个初值即终值的 Animated，颜色却从没补间过。
					on := func() bool { _ = rev.Get(); return g.Any == (i == 1) }
					b := kit.Press(ui.ButtonBase().Label(name).Style(style.Padding(t.Space(1), t.Space(3)), style.Radius(999)).Checked(on)).Key(i)

					b.Style(style.Background(func() style.Color {
						return t.SurfaceHover.Mix(t.Accent, unit(on()))
					}), style.TextColor(func() style.Color {
						return t.Text.Mix(t.AccentText, unit(on()))
					})).Children(func() { ui.Text(name).Style(style.FontWeight(style.Bold)) })
					b.OnClick(func() {
						if on() {
							return
						}
						g.Any = i == 1
						act(sound.Toggle, "joined", depth)
					})
				}
				ui.Box().Style(style.Grow(1))
				pill(o.AddRule, func() {
					g.Rules = append(g.Rules, Rule{Field: fields[0], Op: ops[0]})
					act(sound.Pop, "added rule", depth)
				})
				pill(o.AddGroup, func() {
					g.Groups = append(g.Groups, Query{Rules: []Rule{{Field: fields[0], Op: ops[0]}}})
					act(sound.Pop, "added group", depth)
				})
				if depth > 0 {
					pill(o.RemoveGroup, remove)
				}
			})
			for i := range g.Rules {
				i := i
				ui.Column().Style(style.Width(style.Fill)).Style(unfold(t.Space(2))).Key(i).Children(func() {
					ruleRow(fields, ops, &g.Rules[i], i+1, say, func() {
						kit.Log("QueryBuilder", "edited", "depth", depth, "index", i)
					}, func() {
						g.Rules = slices.Delete(g.Rules, i, i+1)
						act(sound.Delete, "removed rule", depth)
					})
				})
			}
			for i := range g.Groups {
				i := i
				group(&g.Groups[i], depth+1, func() {
					g.Groups = slices.Delete(g.Groups, i, i+1)
					act(sound.Delete, "removed group", depth+1)
				})
			}
		})
	}
	root.Children(func() {
		ui.DynamicOn(rev.Get, func(int) { group(q, 0, nil) })
	})
	return root
}
