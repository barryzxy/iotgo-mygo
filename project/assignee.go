package project

import (
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AssigneeOptions word the picker.
type AssigneeOptions struct{ Title, None string }

// Assignee selects a person with avatars; cue Select.
func Assignee(people []string, selected *int, o AssigneeOptions) ui.Element {
	c := ui.Current()
	if len(people) == 0 || selected == nil || *selected < -1 || *selected >= len(people) {
		panic("project: Assignee needs people and selection")
	}
	unique("Assignee", people)
	def(&o.Title, "Assignee")
	def(&o.None, "Unassigned")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("user-round", o.Title, func() {
			name := o.None
			if *selected >= 0 {
				name = people[*selected]
			}
			kit.Chip(name, s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			for i, name := range people {
				on := i == *selected
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(name)
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.7*unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						display.Avatar(name, nil).Size(t.Space(7), t.Space(7)).FontSize(t.Rem(0.65))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", t.Text.Mix(t.Accent, unit(on)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(b.AnimateColor("ink", t.Text.Mix(t.Accent, unit(on)), ui.Snappy)))
						if on {
							c.Key("check")
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
						}
					})
				})
				if b.Clicked() && !on {
					*selected = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Assignee", "selected", "index", i)
				}
			}
		})
	})
	return root
}
