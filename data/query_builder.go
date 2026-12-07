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

// QueryBuilderOptions tune a QueryBuilder.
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
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	say := ruleCopy{o.Field, o.Op, o.Value, o.Remove}
	act := func(cue sound.Cue, event string, depth int) {
		root.SetChanged()
		sound.Play(cue)
		kit.Log("QueryBuilder", event, "depth", depth)
	}
	var group func(g *Query, depth int) bool
	group = func(g *Query, depth int) (gone bool) {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(style.Palette.Surface.Alpha(0.5 * unit(depth > 0))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(theme.InsetCard.Pad()), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.
			Surface.Alpha(0.5*unit(depth > 0))))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(box, style.Transform{Y: t.Space(2)}, 0).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				for i, name := range []string{o.All, o.Any} {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					on := g.Any == (i == 1)
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(name).Style(style.Padding(t.Space(1), t.Space(3)), style.Radius(999)).Checked(on))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Accent, unit(on)) }, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(t.AccentText, unit(on)) }, ui.Snappy).Get)).Children(func() { ui.Text(name).Style(style.FontWeight(style.Bold)) })
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					b.OnClick(func() {
						if !on {
							g.Any = i == 1
							act(sound.Toggle, "joined", depth)
						}
					})
				}
				ui.Box().Style(style.Grow(1))
				if pill(o.AddRule) {
					g.Rules = append(g.Rules, Rule{Field: fields[0], Op: ops[0]})
					act(sound.Pop, "added rule", depth)
				}
				if pill(o.AddGroup) {
					g.Groups = append(g.Groups, Query{Rules: []Rule{{Field: fields[0], Op: ops[0]}}})
					act(sound.Pop, "added group", depth)
				}
				if depth > 0 && pill(o.RemoveGroup) {
					gone = true
				}
			})
			drop := -1
			for i := range g.Rules {
				c.Key(fmt.Sprint("rule", i))
				edited, remove := ruleRow(fields, ops, &g.Rules[i], i+1, say)
				if edited {
					root.SetChanged()
					kit.Log("QueryBuilder", "edited", "depth", depth, "index", i)
				}
				if remove {
					drop = i
				}
			}
			if drop >= 0 {
				g.Rules = slices.Delete(g.Rules, drop, drop+1)
				act(sound.Delete, "removed rule", depth)
			}
			lost := -1
			for i := range g.Groups {
				c.Key(fmt.Sprint("group", i))
				if group(&g.Groups[i], depth+1) {
					lost = i
				}
			}
			if lost >= 0 {
				g.Groups = slices.Delete(g.Groups, lost, lost+1)
				act(sound.Delete, "removed group", depth+1)
			}
		})
		return gone
	}
	root.Children(func() { group(q, 0) })
	return root
}
