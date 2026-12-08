package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WizardNavOptions tune a WizardNav.
type WizardNavOptions struct {
	Back, Next, Finish string
}

// WizardNav is back, step dots and next or finish.
func WizardNav(label string, step *int, n int, o WizardNavOptions) (root, finish ui.Element) {
	c := ui.Current()
	if label == "" || n < 2 || step == nil || !valid(*step, n) {
		panic(fmt.Sprintf("navigation: WizardNav %q needs two steps and a current one", label))
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Finish, "Finish")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(4))).Label(label)
	sel := ptrInt(step)
	root.Children(func() {
		back := button.Ghost(o.Back).Key("back").Disabled(func() bool { return sel.Peek() == 0 })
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
		// The last step shows Finish, the others Next; redrawn from the step signal.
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
