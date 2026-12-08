package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sitemap is a nested page list fading in.
func Sitemap(label string, list []Node, picked *string) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || picked == nil {
		panic(fmt.Sprintf("navigation: Sitemap %q needs pages and a pick", label))
	}
	nodes("Sitemap", list)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	shown, n := *picked, 0
	var level func(list []Node, parent string, depth int)
	level = func(list []Node, parent string, depth int) {
		for _, node := range list {
			path := node.Label
			if parent != "" {
				path = parent + "/" + node.Label
			}
			b := rowBase(node.Label).Checked(path == shown).Style(s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(3)+float32(depth)*t.Space(5))).Key(path)
			fg := s.Palette.Text
			if path == shown {
				fg = s.Palette.Accent
			}
			kit.Arrive(b, s.Transform{X: -t.Space(2)}, time.Duration(n)*40*time.Millisecond)
			n++
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Children(func() {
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
