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
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, value := range []TaskStatus{Todo, Doing, Done} {
			name := statusText(value, o.Todo, o.Doing, o.Done)
			icon, ink := statusLook(t, value)
			on := *status == value
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(int(value))
			b := pill(name, on, ink, func() {
				c.Key(on)
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(icon, 14).Style(s.TextColor(ink)), s.Transform{Scale: 0.6}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			kit.Stagger(root, b, int(value))
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !on {
				*status = value
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Status", "selected", "status", value)
			}
		}
	})
	return root
}
