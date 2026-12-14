package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sitemap 是nested page list fading in。
func Sitemap(label string, list []Node, picked *string) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || picked == nil {
		panic(fmt.Sprintf("navigation: Sitemap %q needs pages and a pick", label))
	}
	nodes("Sitemap", list)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	// 选中读的是宿主的 *picked：视图只装配一轮，`shown := *picked` 的快照会把它冻在
	// 装配那一眼——宿主从外面换页，行的字色与无障碍树的 Checked 都不动。镜像成信号
	// 再接进读数；rowBase 已经带了 Colors 的 Transition，换页因此真的补间过去。
	shown := kit.MirrorPtr(picked)
	n := 0
	var level func(list []Node, parent string, depth int)
	level = func(list []Node, parent string, depth int) {
		for _, node := range list {
			path := node.Label
			if parent != "" {
				path = parent + "/" + node.Label
			}
			on := func() bool { return path == shown.Get() }
			b := rowBase(node.Label).Checked(on).Style(s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(3)+float32(depth)*t.Space(5))).Key(path)
			kit.Arrive(b, s.Transform{X: -t.Space(2)}, time.Duration(n)*40*time.Millisecond)
			n++
			// 字色直接给成读数：样式绑它就会跟随，不必再套一层 AnimateColorTo——
			// 那个补间的读数里一个信号也没读到，只会每装配一轮多挂一条死 Watch。
			b.Style(s.TextColor(func() s.Color {
				if on() {
					return s.Palette.Accent
				}
				return s.Palette.Text
			})).Children(func() {
				text := ui.Text(node.Label).Style(s.SingleLine(true), s.Width(s.Fill))
				if depth == 0 {
					text.Style(s.FontWeight(s.Bold))
				}
			})
			kit.Click(b, sound.Tap, func() {
				if path != *picked {
					*picked = path
					root.SetChanged()
					kit.Log("Sitemap", "picked", "depth", depth)
				}
			})
			level(node.Children, path, depth+1)
		}
	}
	return root.Children(func() { level(list, "", 0) })
}
