package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterBarOptions 调整 FilterBar。
type FilterBarOptions struct {
	// Clear 是清空全部按钮文案。
	Clear string
}

// FilterBar 是带清空全部的筛选 chip。
func FilterBar(label string, options []string, selected *[]string, o FilterBarOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic(fmt.Sprintf("navigation: FilterBar %q needs a selection", label))
	}
	def(&o.Clear, "Clear all")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	// FilterChips 自持 chip signal 并经 OnChange 上报，
	// 清空按钮跟那里的标志：视图只跑一趟，裸
	// len(*selected) 只是构建时的计数。
	any := ui.NewSignal(len(*selected) > 0)
	return root.Children(func() {
		choice.FilterChips(label, options, selected).OnChange(func() {
			any.Set(len(*selected) > 0)
			root.SetChanged()
			kit.Log("FilterBar", "filtered", "count", len(*selected))
		})
		ui.Show(any.Get, func() {
			ui.Box().Style(s.NoShrink(true)).Style(kit.Enter).Children(func() {
				kit.Click(button.Ghost(o.Clear), sound.Tap, func() {
					*selected = nil
					any.Set(false)
					root.SetChanged()
					kit.Log("FilterBar", "cleared")
				})
			}).Key("clear")
		})
	})
}
