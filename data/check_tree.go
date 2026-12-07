package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node is a label with nested nodes.
type Node struct {
	Label    string
	Children []Node
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// CheckTree cascades checks; checked holds leaf paths.
func CheckTree(label string, nodes []Node, checked *ui.Selection[string]) ui.Element {
	c := ui.Current()
	if label == "" || len(nodes) == 0 || checked == nil {
		panic(fmt.Sprintf("data: CheckTree %q needs nodes and checks", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Role(ui.RoleTree).Label(label)
	// leaves lists the leaf paths under n.
	var leaves func(n Node, path string) []string
	leaves = func(n Node, path string) []string {
		if len(n.Children) == 0 {
			return []string{path}
		}
		var out []string
		for _, k := range n.Children {
			out = append(out, leaves(k, path+"/"+k.Label)...)
		}
		return out
	}
	var level func(ns []Node, at string, depth int)
	level = func(ns []Node, at string, depth int) {
		var names []string
		for _, n := range ns {
			names = append(names, n.Label)
		}
		named("CheckTree", label, names)
		for _, n := range ns {
			path := at + n.Label
			all := leaves(n, path)
			got := 0
			for _, p := range all {
				if checked.Has(p) {
					got++
				}
			}
			on := got == len(all)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(n.Label)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), 0, t.Space(1), t.Space(5)*float32(depth))).Children(func() {
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if checkbox(n.Label, &on, got > 0 && got < len(all)).Changed() {
						for _, p := range all {
							if on {
								checked.Add(p)
							} else {
								checked.Remove(p)
							}
						}
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("CheckTree", "checked", "leaves", len(all), "on", on)
					}
					ui.Text(n.Label)
				})
				level(n.Children, path+"/", depth+1)
			})
		}
	}
	root.Children(func() { level(nodes, "", 0) })
	return root
}
