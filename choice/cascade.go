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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var column = ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{X: -16}, Exit: &ui.Motion{X: -16}}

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
	t := c.Theme()
	root := ui.Row().Label(label).Style(s.AlignSelf(s.Start), s.Align(s.Stretch), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.
		Background), s.Overflow(s.Clip))
	return root.Children(func() {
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
			col := ui.Column().Style(s.Width(t.Space(40)), s.Padding(t.Space(1)), s.Gap(t.Space(0.5))).Transition(column).Key(fmt.Sprintf("%q", (*path)[:depth]))
			if depth > 0 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): a border's sides are an attribute in 1.0: s.BorderWidth(s.Pad(top, end, bottom, start).Logical()) for sides that swap right to left
				col.BorderStartWidth(1).Style(s.BorderColor(s.Palette.Border))
			}
			var next []TreeItem
			col.Children(func() {
				for _, it := range level {
					row := ui.ButtonBase().Label(it.Label).Style(s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Key(it.Label)
					bg, fg := s.Color{}, s.Palette.Text
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if it.Label == chosen {
						bg, fg, next = s.Palette.Accent.Alpha(0.14), s.Palette.Accent, it.Children
					} else if row.Hovered() {
						bg = s.Palette.SurfaceHover
					}
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get)).Style(s.TextColor(fg)).Children(func() {
						ui.Text(it.Label).Style(s.SingleLine(true), s.Grow(1))
						if len(it.Children) > 0 {
							ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						}
					})
					kit.Click(row, sound.Select, func() {
						if it.Label != chosen {
							*path = append(slices.Clone((*path)[:depth]), it.Label)
							root.SetChanged()
							kit.Log("Cascade", "chose", "depth", depth)
						}
					})
				}
			})
			level = next
		}
	})
}
