package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Variable is a name, type, value and children.
type Variable struct {
	Name, Type, Value string
	Children          []Variable
}

// Variables is a titled tree of names, values and types.
func Variables(label string, vars []Variable) ui.Element {
	c := ui.Current()
	if label == "" || len(vars) == 0 {
		panic(fmt.Sprintf("code: Variables %q needs a label and variables", label))
	}
	checkVariables(label, vars)
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(1), t.Space(2), t.Space(1))).Role(ui.RoleTree).Label(label)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2))).Children(func() {
			ui.Icon(icon.Must("braces")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric(fmt.Sprint(len(vars))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
		variableRows(root, vars, 0)
	})
	return root
}

// checkVariables panics on a variable without a name.
func checkVariables(label string, vars []Variable) {
	seen := map[string]bool{}
	for _, v := range vars {
		if v.Name == "" || seen[v.Name] {
			panic(fmt.Sprintf("code: Variables %q variables need unique names", label))
		}
		seen[v.Name] = true
		checkVariables(label, v.Children)
	}
}

// variableRows builds rows of vars at depth; children fold.
func variableRows(root ui.Element, vars []Variable, depth int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	for i, v := range vars {
		if len(v.Children) == 0 {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2)), s.Radius(t.Radius)).
				Role(ui.RoleTreeItem).Label(v.Name).Key(v.Name)
			kit.Arrive(row, s.Transform{X: -t.Space(1)}, time.Duration(i)*30*time.Millisecond).Children(func() {
				ui.Box().Style(s.Width(14), s.Height(14)).Style(s.NoShrink(true))
				variableText(v)
			})
			continue
		}
		// 展开状态是这支自己的：每个分支各一条信号，首层默认打开。
		open := ui.NewSignal(depth == 0)
		// 箭头转角跟展开走：动画值装配时造一次，样式读它。
		turn := ui.AnimateTo(func() float32 { return unit(open.Get()) }, ui.Snappy)
		col := ui.Column().Style(s.Width(s.Fill)).Key(v.Name)
		col.Children(func() {
			btn := kit.Press(ui.ButtonBase().Label(v.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(0.75), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleTreeItem).Expanded(open))
			btnHot := kit.Hover(btn)
			btn.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(btnHot.Get()))
			}, ui.Snappy).Get)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					ch.Style(s.Rotate(func() float32 { return 90 * turn.Get() }))
					variableText(v)
				})
			})
			layout.Collapse(open.Get, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 0, t.Space(3.5))).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 0, t.Space(1)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 0, 1)).Children(func() {
						variableRows(root, v.Children, depth+1)
					})
				})
			})
			btn.OnClick(func() {
				open.Set(!open.Peek())
				sound.Play(sound.Toggle)
				kit.Log("Variables", "open", open.Peek(), "depth", depth)
			})
		})
	}
}

// variableText builds a variable's name, value and type.
func variableText(v Variable) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Text(v.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(t.Accent.Mix(t.Text, 0.35)), s.NoShrink(true))
	kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
	ui.Text(v.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(valueInk(t, v.Value)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	if v.Type != "" {
		kit.Muted(v.Type).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
	}
}
