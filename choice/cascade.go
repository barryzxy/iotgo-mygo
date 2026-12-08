package choice

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var columnEnter = s.Of(
	s.Enter(s.Translate(-16, 0)),
	s.Exit(s.Translate(-16, 0)),
	ui.Animate(&ui.Transition{Position: true, Animation: ui.Snappy}),
)

// Cascade is sliding columns that drill down a tree.
func Cascade(label string, items []TreeItem, path *[]string) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || path == nil {
		panic("choice: " + who("Cascade", label) + " needs a label, items and a path")
	}
	at := items
	for _, step := range *path {
		i := slices.IndexFunc(at, func(it TreeItem) bool { return it.Label == step })
		if i < 0 {
			panic("choice: " + who("Cascade", label) + " path leaves the tree")
		}
		at = at[i].Children
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Label(label).Style(s.AlignSelf(s.Start), s.Align(s.Stretch), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.Overflow(s.Clip))
	rev := ui.NewSignal(0)
	return root.Children(func() {
		ui.Dynamic(func() {
			rev.Get()
			level := items
			for depth := 0; len(level) > 0; depth++ {
				labels := make([]string, len(level))
				for i, it := range level {
					labels[i] = it.Label
				}
				distinct(who("Cascade", label), labels)
				chosen := ""
				if depth < len(*path) {
					chosen = (*path)[depth]
				}
				depth, chosen := depth, chosen
				col := ui.Column().Style(s.Width(t.Space(40)), s.Padding(t.Space(1)), s.Gap(t.Space(0.5)), columnEnter).Key(fmt.Sprintf("%q", slices.Clone((*path)[:depth])))
				if depth > 0 {
					col.Style(s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
				}
				var next []TreeItem
				col.Children(func() {
					for _, it := range level {
						item := it
						row := ui.ButtonBase().Label(item.Label).Style(s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Key(item.Label)
						row.Style(s.Dynamic(func() s.Attr {
							if item.Label == chosen {
								return s.Of(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
							}
							return s.Of(s.Background(s.Color{}), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
						}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
						row.Children(func() {
							ui.Text(item.Label).Style(s.SingleLine(true), s.Grow(1))
							if len(item.Children) > 0 {
								ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
							}
						})
						kit.Click(row, sound.Select, func() {
							if item.Label != chosen {
								*path = append(slices.Clone((*path)[:depth]), item.Label)
								rev.Set(rev.Get() + 1)
								root.SetChanged()
								kit.Log("Cascade", "chose", "depth", depth)
							}
						})
						if item.Label == chosen {
							next = item.Children
						}
					}
				})
				level = next
			}
		})
	})
}
