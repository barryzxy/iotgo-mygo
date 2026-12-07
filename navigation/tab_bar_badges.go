package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabBarBadges are tabs with count badges whose digits roll.
func TabBarBadges(label string, names []string, counts []int, active *int) ui.Element {
	c := ui.Current()
	tabs("TabBarBadges", label, names, active)
	if len(counts) != len(names) {
		panic(fmt.Sprintf("navigation: TabBarBadges %q needs a count per tab", label))
	}
	for _, n := range counts {
		if n < 0 {
			panic(fmt.Sprintf("navigation: TabBarBadges %q counts must not be negative", label))
		}
	}
	t := c.Theme()
	var picked bool
	root, _ := TabBar(active, tabItems(names), TabBarOptions{
		Label: label, Overflow: TabOverflowNone, Changed: func(int) { picked = true },
		Trailing: func(i int, _ float32) {
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			badge := ui.Row().Style(s.Padding(0, t.Space(1.5)), s.Radius(999), s.FontSize(t.Rem(0.75)))
			bg, fg := s.Palette.Surface, s.Palette.TextMuted
			if i == *active {
				bg, fg = s.Palette.Accent, s.Palette.AccentText
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			badge.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
				Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					motion.RollingDigits(int64(counts[i])).Style(s.FontSize(t.Rem(0.75)))
				})
		},
	})
	if picked {
		kit.Log("TabBarBadges", "picked", "index", *active)
	}
	return root
}
