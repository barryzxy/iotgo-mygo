package project

import (
	"slices"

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
	t := ui.Untrack(c.Theme)
	// 选中的是第几个人：宿主 *int 映成一条信号，chip 的名字与每行的脸色都读它，
	// 点一下当场换，而不是把 on 定在装配那一轮。
	sel := ptrInt(selected)
	// at 每次现查名字在名单里的位次：宿主换过顺序后，装配时的下标就指错了人。
	at := func(name string) int {
		return slices.IndexFunc(people, func(p string) bool { return p == name })
	}
	root := card()
	root.Children(func() {
		kit.CardHead("user-round", o.Title, func() {
			kit.Chip(func() string {
				if i := sel.Get(); i >= 0 && i < len(people) {
					return people[i]
				}
				return o.None
			}, s.Palette.Accent)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			for i, name := range people {
				on := func() bool { return sel.Get() == at(name) }
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(name)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(0.7*unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(on()))
				}, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						display.Avatar(name, nil).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.FontSize(t.Rem(0.65)))
						ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
						ui.Show(on, func() {
							kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0).Key("check")
						})
					})
				})
				b.OnClick(func() {
					j := at(name)
					if j < 0 || sel.Peek() == j {
						return
					}
					sel.Set(j)
					sound.Play(sound.Select)
					kit.Log("Assignee", "selected", "index", j)
				})
			}
		})
	})
	return root
}
