package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingDots cycles three dots beside a label.
func LoadingDots(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)))
	// 循环做一次，谁亮由相位算；透明度绑在 LiveOpacity 上，绘制时套用，不重排也不比样式。
	// 旧写法每帧重跑视图才换得 active 前进，1.0 的组件体只跑一次，只能把比较挪进绑定。
	phase := ui.Loop(900*time.Millisecond, ui.Linear)
	return root.Children(func() {
		ui.Text(label)
		for i := range 3 {
			alpha := ui.AnimateTo(func() float32 {
				if int(phase.Get()*3)%3 == i {
					return 1
				}
				return 0.25
			}, ui.Snappy)
			ui.Text(".").Style(ui.LiveOpacity(alpha))
		}
	})
}
