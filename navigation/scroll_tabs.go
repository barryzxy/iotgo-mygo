package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	items := make([]tabItem, len(names))
	for i, name := range names {
		items[i] = tabItem{Label: name}
	}
	arrow := func(name, glyph string, off bool) ui.Element {
		b := kit.Press(ui.ButtonBase(c).Label(name).Tooltip(name).Size(t.Space(8), t.Space(8)).Shrink(0).Center().Radius(t.Radius)).Disabled(off)
		return b.Background(b.AnimateColor("bg", t.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
			ui.Icon(c, icon.Must(glyph)).Size(16, 16)
		})
	}
	root.Children(func() {
		back = arrow(o.Back, "chevron-left", st.X <= 0)
		if kit.Clicked(back, sound.Tap) {
			st.ScrollTo(max(0, st.X-step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", -1)
		}
		res := drawTabs(c.Key("bar"), active, items, tabsConfig{
			look:   lookLine,
			axis:   axisTop,
			flow:   flowScroll,
			scroll: st,
			layout: func(bar ui.Element) { bar.Grow(1).MinWidth(0) },
		})
		res.list.Label(label)
		if res.changed {
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ScrollTabs", "picked", "index", *active)
		}
		forth = arrow(o.Forth, "chevron-right", st.X >= st.MaxX)
		if kit.Clicked(forth, sound.Tap) {
			st.ScrollTo(min(st.MaxX, st.X+step), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", 1)
		}
	})
	used := []float32{st.X, st.MaxX}
	kit.Settle(c, root, used, func() []float32 { return []float32{st.X, st.MaxX} })
	return root, back, forth
}
