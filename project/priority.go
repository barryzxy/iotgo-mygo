package project

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PriorityOptions are the priority labels.
type PriorityOptions struct{ Urgent, High, Medium, Low string }

// Priority selects urgent to low; cue Select.
func Priority(level *PriorityLevel, o PriorityOptions) ui.Element {
	c := ui.Current()
	if level == nil || *level > Low {
		panic("project: Priority needs a level")
	}
	def(&o.Urgent, "Urgent")
	def(&o.High, "High")
	def(&o.Medium, "Medium")
	def(&o.Low, "Low")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, value := range []PriorityLevel{Urgent, High, Medium, Low} {
			name := priorityText(value, o.Urgent, o.High, o.Medium, o.Low)
			icon, ink := priorityLook(t, value)
			on := *level == value
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(int(value))
			b := pill(name, on, ink, func() {
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph(icon, 14).Style(s.TextColor(ink))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			kit.Stagger(root, b, int(value))
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if !on {
					*level = value
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Priority", "selected", "level", value)
				}
			})
		}
	})
	return root
}
