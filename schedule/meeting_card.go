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
	// The join flag is mirrored so the button can report being shut, and the row
	// inside it can pick its glyph and word, on every frame instead of on a
	// pass
	// the old rebuild used to ask for.
	joinedBy := ptrBool(joined)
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
			b := kit.Press(ui.ButtonBase().Label(o.Join).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)).Disabled(joinedBy)).Key("join")
			hovered := hover(b)
			// Joined is a permanent state and hover is a passing one, so the ink
			// mixes both readings: green once inside, brightening under the pointer
			// while there is still a meeting to join.
			ink := func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(hovered())).Mix(t.Success, unit(joinedBy.Get()))
			}
			b.Style(s.Background(ui.AnimateColorTo(ink, ui.Snappy).Get), s.TextColor(s.Palette.AccentText))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// The glyph and the word go together, and only one pair is ever
					// on screen, so the branch that shows is the one that is made.
					ui.Show(joinedBy, func() {
						kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.5}, 0).Key("check")
						ui.Text(o.Joined).Style(s.FontWeight(s.Bold), s.NoShrink(true))
					}, func() {
						kit.Arrive(glyph("video", 14), s.Transform{Scale: 0.5}, 0).Key("video")
						ui.Text(o.Join).Style(s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
			})
			b.OnClick(func() {
				if !joinedBy.Get() {
					joinedBy.Set(true)
					sound.Play(sound.Tap)
					kit.Log("MeetingCard", "joined", "people", len(attendees))
				}
			})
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
