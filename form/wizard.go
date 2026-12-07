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
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	dir := ui.Local(root, "dir", func() float32 { return 1 })
	move := func(by int) {
		*current += by
		*dir = float32(by)
		root.SetChanged()
		kit.Log("Wizard", "step", "index", *current)
	}
	root.Children(func() {
		StepHeader(steps, *current)
		at, shift := *current, *dir*t.Space(8)
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			ui.Column().Key(at).Style(s.Width(s.Fill), s.Gap(t.Space(3))).
				Transition(ui.ElementTransition{Enter: &ui.Motion{X: shift}, Exit: &ui.Motion{X: -shift}}).
				Children(func() { page(at) })
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
