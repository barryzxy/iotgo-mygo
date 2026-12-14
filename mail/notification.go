package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice is one notification row; Detail and Icon are optional.
type Notice struct {
	ID, Text, Detail, Time, Icon string
}

// Notification opens a notification row; cue Tap.
func Notification(notice Notice, opened *bool) ui.Element {
	c := ui.Current()
	if notice.ID == "" || notice.Text == "" || notice.Time == "" || opened == nil {
		panic(fmt.Sprintf("mail: Notification %q needs text, time, and state", notice.ID))
	}
	if notice.Icon == "" {
		notice.Icon = "bell"
	}
	t := ui.Untrack(c.Theme)
	// 已读态镜像成信号：视图只装配一轮，样式读数里没信号就再也不会跑第
	// 二次——点了未读条目，背景不暗回去、字不变细、小红点也不灭。
	// MirrorPtr 是双向的，宿主在列表里批量标读（不走点击）同样接得上。
	openedSig := kit.MirrorPtr(opened)
	root := kit.Press(ui.ButtonBase().Label(notice.Text).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, unit(rootHot.Get())).Mix(s.Palette.Accent.Alpha(0.05), unit(!openedSig.Get()))
	}, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Children(func() {
			tile(notice.Icon, s.Palette.Accent)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// 粗细也得跟着样式绑：原先是装配期的 if，读过一遍就粗不回来了。
				ui.Text(notice.Text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.FontWeight(func() s.Weight {
					if openedSig.Get() {
						return s.Regular
					}
					return s.Bold
				}))
				if notice.Detail != "" {
					kit.Muted(notice.Detail).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
				}
				kit.Muted(notice.Time).Style(s.FontSize(t.Rem(0.7)))
			})
			ui.Box().Style(s.NoShrink(true), s.Padding(t.Space(1), 0, 0, 0)).Children(func() {
				dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999))
				dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(!openedSig.Get())) }, ui.Snappy).Get))
			})
		})
	})
	root.OnClick(func() {
		*opened = true
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("Notification", "opened")
	})
	return root
}
