package project

import (
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaskCard shows title, labels, assignee, and due; it lifts.
func TaskCard(task Task) ui.Element {
	c := ui.Current()
	validTask("TaskCard", task)
	t := ui.Untrack(c.Theme)
	root := kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Role(ui.RoleGroup))
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.5*unit(rootHot.Get())) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() { taskFace(task) })
	return root
}

// taskFace is a task's labels, title, avatar and due line.
func taskFace(task Task) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if len(task.Labels) > 0 {
		row := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1)))
		// 卡片在装配时还没量过，宽度为 0；Size 是布局之后才更新的读数，
		// 标签的 MaxWidth 跟着它走，卡片一窄标签自己就收。
		room := row.Size()
		row.Children(func() {
			for i, label := range task.Labels {
				fitTag(label, labelInk(t, label), func() float32 { return room.Get().Width }).Key(i)
			}
		})
	}
	title := ui.Text(task.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
	if task.Done {
		title.Style(s.Strikethrough(true), s.TextColor(s.Palette.TextMuted))
	}
	if task.Assignee == "" && task.Due == "" {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		if task.Assignee != "" {
			display.Avatar(task.Assignee, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.FontSize(t.Rem(0.6)))
			kit.Muted(task.Assignee).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		} else {
			ui.Box().Style(s.Grow(1))
		}
		if task.Due != "" {
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("calendar", 12)
				ui.Text(task.Due).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
		}
	})
}
