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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Background(root.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6*unit(root.Hovered())), ui.Snappy))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("check")
		check := kit.Press(ui.ButtonBase().Label(task.Title).Size(t.Space(5), t.Space(5)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Checked(*done))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		check.Border(1, check.AnimateColor("line", t.Border.Mix(t.TextMuted, unit(check.Hovered())).Mix(t.Success, unit(*done)), ui.Snappy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		check.Background(check.AnimateColor("bg", s.Palette.Success.Alpha(unit(*done)), ui.Snappy)).TextColor(s.Palette.AccentText)
		check.Children(func() {
			if *done {
				c.Key("mark")
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0)
			}
		})
		// TODO(mygo 1.0): this handler changes *done, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		check.OnClick(func() {
			*done = !*done
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("TaskRow", "toggled", "done", *done)
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(root.AnimateColor("ink", t.Text.Mix(t.TextMuted, unit(*done)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		title := ui.Text(task.Title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(root.AnimateColor("ink", t.Text.Mix(t.TextMuted, unit(*done)), ui.Snappy)))
		if *done {
			// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
			title.Strikethrough()
		}
		if task.Due != "" {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("calendar", 12)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(task.Due).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
		}
		if task.Assignee != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			display.Avatar(task.Assignee, nil).Size(t.Space(6), t.Space(6)).Style(s.FontSize(t.Rem(0.6))).Tooltip(task.Assignee)
		}
	})
	return root
}
