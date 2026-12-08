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
	// The badge is drawn once per tab, so it reads the active index through a
	// function rather than a captured value: the colour glide and the rolling
	// digits both follow *active as the bar switches, and the pick is logged
	// straight from the Changed callback instead of a post-pass flag.
	root, _ := TabBar(active, tabItems(names), TabBarOptions{
		Label: label, Overflow: TabOverflowNone, Changed: func(i int) { kit.Log("TabBarBadges", "picked", "index", i) },
		Trailing: func(c *ui.Context, i int, _ float32) {
			badge := ui.Row().Style(s.Padding(0, t.Space(1.5)), s.Radius(999), s.FontSize(t.Rem(0.75)))
			badge.Style(
				s.Background(ui.AnimateColorTo(func() s.Color {
					if i == *active {
						return s.Palette.Accent
					}
					return s.Palette.Surface
				}, ui.Snappy).Get),
				s.TextColor(ui.AnimateColorTo(func() s.Color {
					if i == *active {
						return s.Palette.AccentText
					}
					return s.Palette.TextMuted
				}, ui.Snappy).Get),
			).Children(func() {
				motion.RollingDigits(func() int64 { return int64(counts[i]) }).Style(s.FontSize(t.Rem(0.75)))
			})
		},
	})
	return root
}
