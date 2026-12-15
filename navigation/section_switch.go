package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SectionSwitch 是压在分节上的一段段开关；分节会滑动。
//
// 选中位住在一支信号里（ptrInt），所以挑中一段时滑动主体会重画：
// kit.Slide 反应式地读自己的 key，把一个裸 *int 当值递进去，第一节就被冻在原位了。
func SectionSwitch(label string, names []string, active *int, section func(i int)) ui.Element {
	c := ui.Current()
	if section == nil {
		panic(fmt.Sprintf("navigation: SectionSwitch %q needs sections", label))
	}
	t := ui.Untrack(c.Theme)
	sel := ptrInt(active)
	root := ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Stretch))
	return root.Children(func() {
		seg := ui.Segmented(sel, names...).Label(label)
		kit.Change(seg, sound.Select, func() { kit.Log("SectionSwitch", "switched", "index", sel.Peek()) })
		// 内容由 Slide 按 sel 重建，取当下值用 Peek。
		kit.Slide(sel, func() { section(sel.Peek()) })
	})
}
