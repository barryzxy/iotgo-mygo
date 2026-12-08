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
	t := ui.Untrack(c.Theme)
	// The choice is mirrored, so the tile and every pill can ask the same signal
	// on the frame they draw: picking one lights the tile and dims the one it
	// replaced without asking the view to be made again.
	chosen := ptrString(choice)
	set := func() bool { return slices.Contains(options, chosen.Get()) }
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)))
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.
				TextMuted.Alpha(0.1).Mix(s.Palette.
				Warning.Alpha(0.14), unit(set()))
		}, ui.Snappy).Get), s.TextColor(func() s.Color { return t.TextMuted.Mix(t.Warning, unit(set())) })).Children(func() {
			ui.Show(set, func() {
				kit.Arrive(glyph("bell-ring", 16), s.Transform{Rotate: -30}, 0).Key("bell-ring")
			}, func() {
				kit.Arrive(glyph("bell", 16), s.Transform{Rotate: -30}, 0).Key("bell")
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
				for _, option := range options {
					b := pill(option, func() bool { return chosen.Get() == option }, s.Palette.Warning, func() {
						ui.Text(option).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					b.OnClick(func() {
						if chosen.Get() != option {
							chosen.Set(option)
							sound.Play(sound.Select)
							kit.Log("Reminder", "selected", "option", option)
						}
					})
				}
			})
		})
	})
	return root
}
