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
	t := ui.Untrack(c.Theme)
	// 选中等级只需一条信号：四颗 chip 都读它，点哪颗哪颗亮。
	levelSig := ui.NewSignal(*level)
	ui.Watch(levelSig.Get, func(v, _ PriorityLevel) { *level = v })
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for _, value := range []PriorityLevel{Urgent, High, Medium, Low} {
			name := priorityText(value, o.Urgent, o.High, o.Medium, o.Low)
			icon, ink := priorityLook(t, value)
			on := func() bool { return levelSig.Get() == value }
			b := pill(name, on, ink, func() {
				glyph(icon, 14).Style(s.TextColor(ink))
				ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			kit.Stagger(root, b, int(value)).Key(int(value))

			b.OnClick(func() {
				if !on() {
					levelSig.Set(value)

					sound.Play(sound.Select)
					kit.Log("Priority", "selected", "level", value)
				}
			})
		}
	})
	return root
}
