package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MeetingCardOptions are the meeting labels.
type MeetingCardOptions struct{ Join, Joined, DateFormat, People string }

// MeetingCard shows a meeting with join and attendees; cue Tap.
func MeetingCard(title string, when time.Time, attendees []string, joined *bool, o MeetingCardOptions) ui.Element {
	c := ui.Current()
	if title == "" || when.IsZero() || len(attendees) == 0 || joined == nil {
		panic(fmt.Sprintf("schedule: MeetingCard %q has invalid data", title))
	}
	for _, name := range attendees {
		if name == "" {
			panic(fmt.Sprintf("schedule: MeetingCard %q has an empty attendee", title))
		}
	}
	def(&o.Join, "Join")
	def(&o.Joined, "Joined")
	def(&o.DateFormat, "Mon, Jan 2 · 15:04")
	def(&o.People, "%d people")
	t := c.Theme()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
			tile("video", s.Palette.Accent)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
				meta("clock", when.Format(o.DateFormat))
			})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("join")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(o.Join).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)).Disabled(*joined))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			ink := t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.Success, unit(*joined))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", ink, ui.Snappy)).TextColor(s.Palette.AccentText)
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					name, text := "video", o.Join
					if *joined {
						name, text = "check", o.Joined
					}
					c.Key(name)
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(name, 14), s.Transform{Scale: 0.5}, 0)
					ui.Text(text).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !*joined {
				*joined = true
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("MeetingCard", "joined", "people", len(attendees))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			display.AvatarGroup(attendees, display.AvatarGroupOptions{Max: 4})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.People, len(attendees))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
		})
	})
	return root
}
