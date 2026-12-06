package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// ScrollTabsOptions tune ScrollTabs.
type ScrollTabsOptions struct {
	// Back and Forth name the arrow buttons.
	Back, Forth string
}

// ScrollTabs are overflowing tabs with arrow buttons.
func ScrollTabs(c *ui.Context, label string, names []string, active *int, o ScrollTabsOptions) (root, back, forth ui.Element) {
	tabs("ScrollTabs", label, names, active)
	def(&o.Back, "Scroll back")
	def(&o.Forth, "Scroll forward")
	t := c.Theme()
	root = ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(t.Space(1))
	st := ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	step := t.Space(40)
	var picked bool
	arrow := func(name, glyph string, off bool) ui.Element {
		b := kit.Press(ui.ButtonBase(c).Label(name).Tooltip(name).Size(t.Space(8), t.Space(8)).Shrink(0).Center().Radius(t.Radius)).Disabled(off)
		return b.Background(b.AnimateColor("bg", t.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
			ui.Icon(c, icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx)
		})
	}
	root.Children(func() {
		back = arrow(o.Back, "chevron-left", st.X <= 0)
		if kit.Clicked(back, sound.Tap) {
			st.ScrollTo(max(0, st.X-step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", -1)
		}
		// 引擎的 root 是内层那条栏，宿主拿到的是外面这只 Row，所以只有这个门面
		// 还得自己把变更标到 root 上。
		TabBar(c.Key("bar"), active, tabItems(names), TabBarOptions{
			Label: label, Overflow: TabOverflowScroll, ScrollState: st,
			Changed: func(int) { picked = true },
			Layout:  func(bar ui.Element) { bar.Grow(1).MinWidth(0) },
		})
		forth = arrow(o.Forth, "chevron-right", st.X >= st.MaxX)
		if kit.Clicked(forth, sound.Tap) {
			st.ScrollTo(min(st.MaxX, st.X+step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", 1)
		}
	})
	if picked {
		root.SetChanged()
		kit.Log("ScrollTabs", "picked", "index", *active)
	}
	used := []float32{st.X, st.MaxX}
	kit.Settle(c, root, used, func() []float32 { return []float32{st.X, st.MaxX} })
	return root, back, forth
}
