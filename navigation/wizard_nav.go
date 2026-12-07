package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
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
	shown := *step
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		back := button.Ghost(c.Key("back"), o.Back).Disabled(shown == 0)
		back.OnClick(func() {
			*step = shown - 1
			root.SetChanged()
			kit.Log("WizardNav", "moved", "step", *step)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Grow(1), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			for i := range n {
				pip(ui.Box(), i == shown).Key(i)
			}
		})
		if shown == n-1 {
			finish = button.Solid(c.Key("finish"), o.Finish)
			finish.OnClick(func() {
				kit.Log("WizardNav", "finished")
			})
			return
		}
		// TODO(mygo 1.0): this handler changes *step, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		button.Solid(c.Key("next"), o.Next).OnClick(func() {
			*step = shown + 1
			root.SetChanged()
			kit.Log("WizardNav", "moved", "step", *step)
		})
	})
	return root, finish
}
