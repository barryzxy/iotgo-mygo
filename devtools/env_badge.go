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
	t := c.Theme()
	ink := stageInk(t, stage)
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).
		Role(ui.RoleStatus)
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Background(root.AnimateColor("bg", ink.Alpha(0.12), ui.Snappy)).Border(1, root.AnimateColor("line", ink.Alpha(0.4), ui.Snappy))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.85}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(stage)
		dot := ui.Box().Size(t.Space(2), t.Space(2)).Style(s.Radius(999), s.Background(ink))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(dot, s.Transform{Scale: 2.4}, 120*time.Millisecond)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Stages[stage]).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
	return root
}
