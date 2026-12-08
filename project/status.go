package project

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusOptions are the status labels.
type StatusOptions struct{ Todo, Doing, Done string }

// Status selects status with colored dots; cue Select.
func Status(status *TaskStatus, o StatusOptions) ui.Element {
	c := ui.Current()
	if status == nil || *status > Done {
		panic("project: Status needs a state")
	}
	def(&o.Todo, "To do")
	def(&o.Doing, "Doing")
	def(&o.Done, "Done")
	t := c.Theme()
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for _, value := range []TaskStatus{Todo, Doing, Done} {
			name := statusText(value, o.Todo, o.Doing, o.Done)
			icon, ink := statusLook(t, value)
			on := *status == value

			b := pill(name, on, ink, func() {
				kit.Arrive(glyph(icon, 14).Style(s.TextColor(ink)), s.Transform{Scale: 0.6}, 0).Key(on)
				ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			kit.Stagger(root, b, int(value)).Key(int(value))

			b.OnClick(func() {
				if !on {
					*status = value
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Status", "selected", "status", value)
				}
			})
		}
	})
	return root
}
