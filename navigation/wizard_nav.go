package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WizardNavOptions 调整 WizardNav。
type WizardNavOptions struct {
	Back, Next, Finish string
}

// WizardNav 是后退、步骤点，以及下一步或完成。
func WizardNav(label string, step *int, n int, o WizardNavOptions) (root, finish ui.Element) {
	c := ui.Current()
	if label == "" || n < 2 || step == nil || !valid(*step, n) {
		panic(fmt.Sprintf("navigation: WizardNav %q needs two steps and a current one", label))
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Finish, "Finish")
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(4))).Label(label)
	sel := ptrInt(step)
	root.Children(func() {
		// 用 Get 而不是 Peek：响应式的 Disabled 必须订阅这支步骤信号，否则它在
		// 第 0 步算一次就定了，后退按钮从此永远灰着。
		back := button.Ghost(o.Back).Key("back").Disabled(func() bool { return sel.Get() == 0 })
		kit.Click(back, sound.Tap, func() {
			if p := sel.Peek() - 1; p >= 0 {
				sel.Set(p)
				kit.Log("WizardNav", "moved", "step", p)
			}
		})
		ui.Row().Style(s.Grow(1), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			for i := range n {
				pip(ui.Box(), func() bool { return i == sel.Get() }).Key(i)
			}
		})
		// 最后一步显示完成，其余显示下一步；这是从步骤信号重画出来的。
		ui.Dynamic(func() {
			if sel.Get() == n-1 {
				finish = kit.Click(button.Solid(o.Finish).Key("finish"), sound.Tap, func() {
					kit.Log("WizardNav", "finished")
				})
				return
			}
			kit.Click(button.Solid(o.Next).Key("next"), sound.Tap, func() {
				if p := sel.Peek() + 1; p < n {
					sel.Set(p)
					kit.Log("WizardNav", "moved", "step", p)
				}
			})
		})
	})
	return root, finish
}
