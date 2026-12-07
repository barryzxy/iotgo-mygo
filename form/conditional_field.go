package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConditionalField shows content under a switch; its height springs.
func ConditionalField(label string, on *bool, content func()) ui.Element {
	c := ui.Current()
	if label == "" || on == nil || content == nil {
		panic("form: ConditionalField needs a label, a switch and content")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	spring := ui.Bouncy
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		choice.Switch(label, on).OnChange(func() {
			root.SetChanged()
			kit.Log("ConditionalField", "toggled", "on", *on)
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *on {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			ui.Column().Key("more").Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Overflow(s.Clip)).
				Transition(ui.ElementTransition{Animation: &spring, Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}).
				Children(content)
		}
	})
}
