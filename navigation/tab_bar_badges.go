package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabBarBadges 是带计数角标、数字会滚动的标签。counts 是一个读数器而不是一片切片，
// 因为视图只跑一趟：角标能滚到新数字，只在它读到的那个数字自己把变化订阅了才行
// （比如一支信号的 Get），而宿主改一片普通切片只会让数字停在最初那几个值上。
func TabBarBadges(label string, names []string, counts func() []int, active *int) ui.Element {
	c := ui.Current()
	tabs("TabBarBadges", label, names, active)
	if counts == nil {
		panic(fmt.Sprintf("navigation: TabBarBadges %q needs a count per tab", label))
	}
	// 校验只在装配这轮读一眼，包进 ui.Untrack 是说清这里本就不打算订阅：
	// 角标的数字另有 `countAt` 在滚动数字的读数闭包里现读，不靠这两行。
	seed := ui.Untrack(counts)
	if len(seed) != len(names) {
		panic(fmt.Sprintf("navigation: TabBarBadges %q needs a count per tab", label))
	}
	for _, n := range seed {
		if n < 0 {
			panic(fmt.Sprintf("navigation: TabBarBadges %q counts must not be negative", label))
		}
	}
	t := ui.Untrack(c.Theme)
	// 角标每个标签只画一次，所以当前位活在一支由 Changed 喂着的信号里：颜色的滑动
	// 与滚动的数字都跟着它走，而挑中这一下是直接从回调里记的，不再靠一趟之后的标志。
	cur := ui.NewSignal(*active)
	root, _ := TabBar(active, tabItems(names), TabBarOptions{
		Label: label, Overflow: TabOverflowNone, Changed: func(i int) {
			cur.Set(i)
			kit.Log("TabBarBadges", "picked", "index", i)
		},
		Trailing: func(i int, _ float32) {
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
				// 每次读数器触发时按标签的索引去读那片切片，于是数字就地滚动，
				// 而不是整条条带重新装配。
				motion.RollingDigits(func() int64 { return int64(countAt(counts, i)) }).Style(s.FontSize(t.Rem(0.75)))
			})
		},
	})
	return root
}

// countAt 透过读数器去读第 i 个计数：宿主把列表缩到条带底下时，宁可让角标停在零，
// 也不把整个窗口掀下来。
func countAt(counts func() []int, i int) int {
	got := counts()
	if i < 0 || i >= len(got) {
		return 0
	}
	return got[i]
}
