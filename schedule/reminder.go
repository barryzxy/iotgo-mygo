package schedule

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReminderOptions are the reminder labels.
type ReminderOptions struct{ Label string }

// Reminder selects remind-me options; cue Select.
func Reminder(choice *string, options []string, o ReminderOptions) ui.Element {
	c := ui.Current()
	if choice == nil || len(options) == 0 {
		panic("schedule: Reminder needs options")
	}
	for i, option := range options {
		if option == "" || slices.Contains(options[:i], option) {
			panic(fmt.Sprintf("schedule: Reminder option %q is empty or repeated", option))
		}
	}
	def(&o.Label, "Remind me")
	t := c.Theme()
	set := slices.Contains(options, *choice)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)))
	root.Children(func() {
		// TODO(mygo 1.0): .Background(root.AnimateColor("tile", s.Palette.TextMuted.Alpha(0.1).Mix(s.Palette.Warning.Alpha(0.14), unit(set)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Warning, unit(set))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(root.AnimateColor("tile", s.Palette.
			TextMuted.Alpha(0.1).Mix(s.Palette.
			Warning.Alpha(0.14), unit(set)), ui.Snappy)), s.TextColor(t.TextMuted.Mix(t.Warning, unit(set)))).Children(func() {
			name := "bell"
			if set {
				name = "bell-ring"
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(name)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(glyph(name, 16), s.Transform{Rotate: -30}, 0)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
				for _, option := range options {
					c.Key(option)
					b := pill(option, *choice == option, s.Palette.Warning, func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(option).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && *choice != option {
						*choice = option
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Reminder", "selected", "option", option)
					}
				}
			})
		})
	})
	return root
}
