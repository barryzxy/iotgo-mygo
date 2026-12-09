package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node 是带嵌套节点的标签。
type Node struct {
	Label    string
	Children []Node
}

// CheckTree 级联勾选；checked 存叶子路径。
func CheckTree(label string, nodes []Node, checked *ui.Set[string]) ui.Element {
	c := ui.Current()
	if label == "" || len(nodes) == 0 || checked == nil {
		panic(fmt.Sprintf("data: CheckTree %q needs nodes and checks", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Role(ui.RoleTree).Label(label)
	// leaves 列出 n 下各叶子路径。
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
			// 各框随集合变化自计叶子，父节点可自变 mixed；
			// 1.0 只装配一次，不会为它重读集合。
			got := ui.NewMemo(func() int {
				k := 0
				for _, p := range all {
					if checked.Has(p) {
						k++
					}
				}
				return k
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), 0, t.Space(1), t.Space(5)*float32(depth))).Children(func() {
					on := mirror(func() bool { return got.Get() == len(all) })
					triBox(n.Label, on, func() bool { return got.Get() > 0 && got.Get() < len(all) }).OnChange(func() {
						for _, p := range all {
							if on.Get() {
								checked.Add(p)
							} else {
								checked.Delete(p)
							}
						}
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("CheckTree", "checked", "leaves", len(all), "on", on.Get())
					})
					ui.Text(n.Label)
				})
				level(n.Children, path+"/", depth+1)
			}).Key(n.Label)
		}
	}
	root.Children(func() { level(nodes, "", 0) })
	return root
}
