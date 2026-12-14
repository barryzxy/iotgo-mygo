package project

import (
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaskRow checks a task; the title strikes; cue Toggle.
func TaskRow(task Task, done *bool) ui.Element {
	c := ui.Current()
	validTask("TaskRow", task)
	if done == nil {
		panic("project: TaskRow needs done")
	}
	t := ui.Untrack(c.Theme)
	// 完成态镜像成信号：视图只装配一轮，OnClick 翻的是宿主的 *done，而样式读数里
	// 一个信号都没有——勾选之后颜色不变、删除线也不来。走 MirrorPtr 是双向的，
	// 宿主在外面自己把 *done 改了（归档、批量勾选），这一行同样跟着亮。
	doneSig := kit.MirrorPtr(done)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Role(ui.RoleGroup)
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return s.Palette.SurfaceHover.Alpha(0.6 * unit(rootHot.Get()))
	}, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		check := kit.Press(ui.ButtonBase().Label(task.Title).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Checked(doneSig.Get).Key("check")
		checkHot := kit.
			Hover(check)

		check.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
			return t.Border.Mix(t.TextMuted, unit(checkHot.Get())).Mix(t.Success, unit(doneSig.Get()))
		}, ui.Snappy).Get))
		check.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Success.Alpha(unit(doneSig.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		// 勾形得跟着完成态出现与消失，所以放进 DynamicOn 而不是装配期的 if：装配体只跑
		// 一轮，那一趟没画上的东西，勾上之后没人补一句。
		check.Children(func() {
			ui.DynamicOn(doneSig.Get, func(on bool) {
				if on {
					kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0).Key("mark")
				}
			})
		})
		check.OnClick(func() {
			*done = !*done

			sound.Play(sound.Toggle)
			kit.Log("TaskRow", "toggled", "done", *done)
		})
		// 删除线同样式一起绑：原先是装配期的 if，这一趟没挂上就再也没人挂。
		ui.Text(task.Title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.TextMuted, unit(doneSig.Get())) }, ui.Snappy).Get), s.Strikethrough(doneSig.Get))
		if task.Due != "" {
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("calendar", 12)
				ui.Text(task.Due).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
		}
		if task.Assignee != "" {
			display.Avatar(task.Assignee, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.FontSize(t.Rem(0.6))).Tooltip(task.Assignee)
		}
	})
	return root
}
