package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attendee is one attendee and response.
type Attendee struct {
	Name     string
	Response RSVPResponse
}

// AttendeesOptions word the list; Going takes a count.
type AttendeesOptions struct{ Title, Going, Yes, Maybe, No, Waiting string }

// Attendees shows avatars with responses.
func Attendees(people []Attendee, o AttendeesOptions) ui.Element {
	c := ui.Current()
	if len(people) == 0 {
		panic("schedule: Attendees needs people")
	}
	def(&o.Title, "Attendees")
	def(&o.Going, "%d going")
	def(&o.Yes, "Going")
	def(&o.Maybe, "Maybe")
	def(&o.No, "Declined")
	def(&o.Waiting, "Awaiting")
	t := c.Theme()
	going := 0
	for _, person := range people {
		if person.Name == "" || person.Response > No {
			panic(fmt.Sprintf("schedule: Attendees has an invalid person %q", person.Name))
		}
		if person.Response == Yes {
			going++
		}
	}
	root := card()
	root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(fmt.Sprintf(o.Going, going), s.Palette.Success) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0))
		list.Children(func() {
			for i, person := range people {
				name, text, ink := "clock", o.Waiting, s.Palette.TextMuted
				switch person.Response {
				case Yes:
					name, text, ink = "circle-check", o.Yes, s.Palette.Success
				case Maybe:
					name, text, ink = "circle-help", o.Maybe, s.Palette.Warning
				case No:
					name, text, ink = "circle-x", o.No, s.Palette.Danger
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6*unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					display.Avatar(person.Name, nil).Size(t.Space(8), t.Space(8))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(person.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).Children(func() {
						glyph(name, 12)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
			}
		})
	})
	return root
}
