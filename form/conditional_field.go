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
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	spring := ui.Bouncy
	return root.Children(func() {
		choice.Switch(label, on).OnChange(func() {
			root.SetChanged()
			kit.Log("ConditionalField", "toggled", "on", *on)
		})
		if *on {
			ui.Column().Key("more").Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Overflow(s.Clip)).
				Transition(ui.ElementTransition{Animation: &spring, Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}).
				Children(content)
		}
	})
}
