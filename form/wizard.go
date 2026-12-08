package form

import (
	"time"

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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)))
	// The step is the caller's pointer, mirrored as the signal the pages
	// follow: a step moved from outside lands here a tick later.
	at := ptrInt(current)
	dir := ui.NewSignal(1)
	move := func(by int) {
		dir.Set(by)
		at.Set(at.Peek() + by)
		kit.Log("Wizard", "step", "index", at.Peek())
	}
	root.Children(func() {
		ui.DynamicOn(at.Get, func(i int) {
			StepHeader(steps, i)
			shift := float32(dir.Peek()) * t.Space(8)
			ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
				// The page is keyed by its step, so the one that goes leaves the
				// way the one coming in arrived from.
				ui.Column().Key(i).Style(s.Width(s.Fill), s.Gap(t.Space(3)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true})).
					Style(s.Enter(s.X(shift))).Style(s.Exit(s.X(-shift))).
					Children(func() { page(i) })
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(t.Space(2))).Children(func() {
				kit.Click(button.Ghost(o.Back).Disabled(i == 0), sound.Tap, func() { move(-1) })
				if i < len(steps)-1 {
					kit.Click(primary(o.Next), sound.Tap, func() { move(1) })
					return
				}
				finish = primary(o.Finish)
				kit.Click(finish, sound.Success, func() {
					kit.Log("Wizard", "finish", "steps", len(steps))
				})
			})
		})
	})
	return root, finish
}
