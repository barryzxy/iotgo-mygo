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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	shown, n := *picked, 0
	var level func(list []Node, parent string, depth int)
	level = func(list []Node, parent string, depth int) {
		for _, node := range list {
			path := node.Label
			if parent != "" {
				path = parent + "/" + node.Label
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(path)
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := rowBase(node.Label).Checked(path == shown).Style(s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(3)+float32(depth)*t.Space(5)))
			fg := s.Palette.Text
			if path == shown {
				fg = s.Palette.Accent
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{X: -t.Space(2)}, time.Duration(n)*40*time.Millisecond)
			n++
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.TextColor(b.AnimateColor("fg", fg, ui.Snappy)).Children(func() {
				text := ui.Text(node.Label).Style(s.SingleLine(true), s.Width(s.Fill))
				if depth == 0 {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					text.Bold()
				}
			})
			if kit.Clicked(b, sound.Tap) && path != *picked {
				*picked = path
				root.SetChanged()
				kit.Log("Sitemap", "picked", "depth", depth)
			}
			level(node.Children, path, depth+1)
		}
	}
	return root.Children(func() { level(list, "", 0) })
}
