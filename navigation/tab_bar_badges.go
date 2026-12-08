package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabBarBadges are tabs with count badges whose digits roll. counts is a
// reader, not a slice, because the view runs once: a badge can roll to a
// new number only when the number it reads subscribes it (a signal's Get,
// say), and a plain slice changed by the host would leave the digits at
// their first values.
func TabBarBadges(label string, names []string, counts func() []int, active *int) ui.Element {
	c := ui.Current()
	tabs("TabBarBadges", label, names, active)
	if counts == nil {
		panic(fmt.Sprintf("navigation: TabBarBadges %q needs a count per tab", label))
	}
	if got := counts(); len(got) != len(names) {
		panic(fmt.Sprintf("navigation: TabBarBadges %q needs a count per tab", label))
	}
	for _, n := range counts() {
		if n < 0 {
			panic(fmt.Sprintf("navigation: TabBarBadges %q counts must not be negative", label))
		}
	}
	t := ui.Untrack(c.Theme)
	// The badge is drawn once per tab, so the active index lives in a signal
	// fed by Changed: the colour glide and the rolling digits both follow it,
	// and the pick is logged straight from the callback instead of a
	// post-pass flag.
	cur := ui.NewSignal(*active)
	root, _ := TabBar(active, tabItems(names), TabBarOptions{
		Label: label, Overflow: TabOverflowNone, Changed: func(i int) {
			cur.Set(i)
			kit.Log("TabBarBadges", "picked", "index", i)
		},
		Trailing: func(c *ui.Context, i int, _ float32) {
			badge := ui.Row().Style(s.Padding(0, t.Space(1.5)), s.Radius(999), s.FontSize(t.Rem(0.75)))
			badge.Style(
				s.Background(ui.AnimateColorTo(func() s.Color {
					if i == cur.Get() {
						return s.Palette.Accent
					}
					return s.Palette.Surface
				}, ui.Snappy).Get),
				s.TextColor(ui.AnimateColorTo(func() s.Color {
					if i == cur.Get() {
						return s.Palette.AccentText
					}
					return s.Palette.TextMuted
				}, ui.Snappy).Get),
			).Children(func() {
				// Reads the slice at the tab's index each time the reader fires, so
				// the digits roll in place instead of the whole bar remounting.
				motion.RollingDigits(func() int64 { return int64(countAt(counts, i)) }).Style(s.FontSize(t.Rem(0.75)))
			})
		},
	})
	return root
}

// countAt reads count i through read, holding the badge at zero rather than
// taking the window down when a host shrinks its list under the bar.
func countAt(counts func() []int, i int) int {
	got := counts()
	if i < 0 || i >= len(got) {
		return 0
	}
	return got[i]
}
