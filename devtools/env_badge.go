package devtools

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnvBadgeOptions name the four stages.
type EnvBadgeOptions struct{ Stages [4]string }

// EnvBadge is an environment pill colored by stage.
func EnvBadge(stage Stage, o EnvBadgeOptions) ui.Element {
	c := ui.Current()
	validStage("EnvBadge", stage)
	for i, name := range [...]string{"Development", "Preview", "Staging", "Production"} {
		def(&o.Stages[i], name)
	}
	t := ui.Untrack(c.Theme)
	ink := stageInk(t, stage)
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).
		Role(ui.RoleStatus)
	// 底色与边框都是 stage 当场定下的常量：值再不会变，挂一对永不更新的补间
	// 反而多两座空转的观察者（拿 block 里的固定 stage 一跑就被巡检报成静态效应）。
	// 入场那一下另有 kit.Arrive 担着，不是靠这两条补间。
	root.Style(s.Background(ink.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(ink.Alpha(0.4)))
	kit.Arrive(root, s.Transform{Scale: 0.85}, 0)
	root.Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(ink)).Key(stage)
		kit.Arrive(dot, s.Transform{Scale: 2.4}, 120*time.Millisecond)
		ui.Text(o.Stages[stage]).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
	return root
}
