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
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(1), t.Space(2), t.Space(1))).Role(ui.RoleTree).Label(label)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2))).Children(func() {
			ui.Icon(icon.Must("braces")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
	for i, v := range vars {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(v.Name)
		if len(v.Children) == 0 {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2)), s.Radius(t.Radius)).
				Role(ui.RoleTreeItem).Label(v.Name)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{X: -t.Space(1)}, time.Duration(i)*30*time.Millisecond).Children(func() {
				ui.Box().Style(s.Width(14), s.Height(14)).Style(s.NoShrink(true))
				variableText(v)
			})
			continue
		}
		col := ui.Column().Style(s.Width(s.Fill))
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		open := ui.Local(col, "open", func() bool { return depth == 0 })
		var btn ui.Element
		col.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			btn = kit.Press(ui.ButtonBase().Label(v.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(0.75), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleTreeItem).Expanded(*open))
			btn.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(btn.Hovered())) }, ui.Snappy).Get)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					ch.Style(s.Rotate(90 * ch.AnimateTo("turn", unit(*open), ui.Snappy)))
					variableText(v)
				})
			})
			layout.Collapse(*open, func() {
				// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 0, t.Space(3.5))).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 0, t.Space(1)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 0, 1)).Children(func() {
						variableRows(root, v.Children, depth+1)
					})
				})
			})
		})
		btn.OnClick(func() {
			*open = !*open
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Variables", "open", *open, "depth", depth)
		})
	}
}

// variableText builds a variable's name, value and type.
func variableText(v Variable) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(t.Accent.Mix(t.Text, 0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(v.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(t.Accent.Mix(t.Text, 0.35)), s.NoShrink(true))
	// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
	// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(valueInk(t, v.Value)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(v.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(valueInk(t, v.Value)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	if v.Type != "" {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(v.Type).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
	}
}
