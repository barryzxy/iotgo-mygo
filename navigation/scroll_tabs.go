package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollTabsOptions tune ScrollTabs.
type ScrollTabsOptions struct {
	// Back and Forth name the arrow buttons.
	Back, Forth string
}

// ScrollTabs are overflowing tabs with arrow buttons.
func ScrollTabs(label string, names []string, active *int, o ScrollTabsOptions) (root, back, forth ui.Element) {
	c := ui.Current()
	tabs("ScrollTabs", label, names, active)
	def(&o.Back, "Scroll back")
	def(&o.Forth, "Scroll forward")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	step := t.Space(40)
	var picked bool
	arrow := func(name, glyph string, off bool) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Disabled(off)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
	}
	root.Children(func() {
		back = arrow(o.Back, "chevron-left", st.X <= 0)
		kit.Click(back, sound.Tap, func() {
			st.ScrollTo(max(0, st.X-step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", -1)
		})
		// 引擎的 root 是内层那条栏，宿主拿到的是外面这只 Row，所以只有这个门面
		// 还得自己把变更标到 root 上。
		// TODO(mygo 1.0): TabBar no longer takes a context: give the key to the element it makes with .Key
		TabBar(active, tabItems(names), TabBarOptions{
			Label: label, Overflow: TabOverflowScroll, ScrollState: st,
			Changed: func(int) { picked = true },
			Layout:  func(bar ui.Element) { bar.Style(s.Grow(1)).Style(s.MinWidth(0)) },
		})
		forth = arrow(o.Forth, "chevron-right", st.X >= st.MaxX)
		kit.Click(forth, sound.Tap, func() {
			st.ScrollTo(min(st.MaxX, st.X+step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", 1)
		})
	})
	if picked {
		root.SetChanged()
		kit.Log("ScrollTabs", "picked", "index", *active)
	}
	used := []float32{st.X, st.MaxX}
	kit.Settle(root, used, func() []float32 { return []float32{st.X, st.MaxX} })
	return root, back, forth
}
