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
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.4) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Scale: 0.85}, 0)
	root.Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(ink)).Key(stage)
		kit.Arrive(dot, s.Transform{Scale: 2.4}, 120*time.Millisecond)
		ui.Text(o.Stages[stage]).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
	return root
}
