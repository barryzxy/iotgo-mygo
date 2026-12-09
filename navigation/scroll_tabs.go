package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollTabsOptions 调整 ScrollTabs。
type ScrollTabsOptions struct {
	// Back 和 Forth 命名箭头按钮。
	Back, Forth string
}

// ScrollTab 是带有箭头按钮的溢出选项卡。
func ScrollTabs(label string, names []string, active *int, o ScrollTabsOptions) (root, back, forth ui.Element) {
	c := ui.Current()
	tabs("ScrollTabs", label, names, active)
	def(&o.Back, "Scroll back")
	def(&o.Forth, "Scroll forward")
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)))
	st := ui.NewScrollState()
	step := t.Space(40)
	// 箭头在其自己的条带末端被禁用，并在悬停时亮起；
	// both
	// 通过函数读取实时状态，使按钮变灰并随着
	// 条带滚动，而不重新运行视图。
	arrow := func(name, glyph string, off func() bool) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Disabled(off)
		hot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(hot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		return b
	}
	root.Children(func() {
		back = arrow(o.Back, "chevron-left", func() bool { return st.X() <= 0 })
		kit.Click(back, sound.Tap, func() {
			st.ScrollTo(max(0, st.X()-step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", -1)
		})
		// 引擎的 root 是内层那条栏，宿主拿到的是外面这只 Row，所以只有这个门面
		// 还得自己把变更标到 root 上。
		TabBar(active, tabItems(names), TabBarOptions{
			Label: label, Overflow: TabOverflowScroll, ScrollState: st,
			Changed: func(i int) { kit.Log("ScrollTabs", "picked", "index", i) },
			Layout:  func(bar ui.Element) { bar.Style(s.Grow(1)).Style(s.MinWidth(0)) },
		})
		forth = arrow(o.Forth, "chevron-right", func() bool { return st.X() >= st.MaxX() })
		kit.Click(forth, sound.Tap, func() {
			st.ScrollTo(min(st.MaxX(), st.X()+step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", 1)
		})
	})
	// 种子那一份取快照：Settle 只拿它定起手值，之后怎么动由它自己那条 binding 管。
	kit.Settle(root, ui.Untrack(func() []float32 { return []float32{st.X(), st.MaxX()} }), func() []float32 { return []float32{st.X(), st.MaxX()} })
	return root, back, forth
}
