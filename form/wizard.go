package form

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WizardOptions tune a Wizard.
type WizardOptions struct {
	// Back, Next and Finish are button copy.
	Back, Next, Finish string
}

// Wizard pages through steps with Back and Next; pages slide.
func Wizard(steps []string, current *int, page func(i int), o WizardOptions) (root, finish ui.Element) {
	c := ui.Current()
	if current == nil || page == nil {
		panic("form: Wizard needs a current step and pages")
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Finish, "Finish")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)))
	dir := ui.NewSignal[float32](1)
	move := func(by int) {
		*current += by
		dir.Set(float32(by))
		root.SetChanged()
		kit.Log("Wizard", "step", "index", *current)
	}
	root.Children(func() {
		StepHeader(steps, *current)
		at, shift := *current, dir.Peek()*t.Space(8)
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			ui.Column().Key(at).Style(s.Width(s.Fill), s.Gap(t.Space(3))).
				Transition(ui.ElementTransition{Enter: &ui.Motion{X: shift}, Exit: &ui.Motion{X: -shift}}).
				Children(func() { page(at) })
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(t.Space(2))).Children(func() {
			button.Ghost(o.Back).Disabled(at == 0).OnClick(func() {
				move(-1)
			})
			if at < len(steps)-1 {
				kit.Click(primary(o.Next), sound.Tap, func() {
					move(1)
				})
				return
			}
			finish = primary(o.Finish)
			kit.Click(finish, sound.Success, func() {
				kit.Log("Wizard", "finish", "steps", len(steps))
			})
		})
	})
	return root, finish
}
