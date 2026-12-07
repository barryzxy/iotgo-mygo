package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeOffStatus is where a leave request stands.
type TimeOffStatus uint8

const (
	Pending TimeOffStatus = iota
	Approved
	Declined
)

// TimeOffRequest is one leave request; Kind is optional.
type TimeOffRequest struct {
	Name, Kind, Range string
	Status            TimeOffStatus
}

// TimeOffOptions word the list; Waiting takes a count.
type TimeOffOptions struct{ Title, Waiting, Pending, Approved, Declined string }

// TimeOff shows requests with status.
func TimeOff(requests []TimeOffRequest, o TimeOffOptions) ui.Element {
	c := ui.Current()
	if len(requests) == 0 {
		panic("schedule: TimeOff needs requests")
	}
	def(&o.Title, "Time off")
	def(&o.Waiting, "%d pending")
	def(&o.Pending, "Pending")
	def(&o.Approved, "Approved")
	def(&o.Declined, "Declined")
	t := c.Theme()
	waiting := 0
	for _, request := range requests {
		if request.Name == "" || request.Range == "" || request.Status > Declined {
			panic(fmt.Sprintf("schedule: TimeOff has an invalid request for %q", request.Name))
		}
		if request.Status == Pending {
			waiting++
		}
	}
	root := card()
	root.Children(func() {
		kit.CardHead("plane", o.Title, func() { kit.Chip(fmt.Sprintf(o.Waiting, waiting), s.Palette.Warning) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0))
		list.Children(func() {
			for i, request := range requests {
				name, text, ink := "clock", o.Pending, s.Palette.Warning
				switch request.Status {
				case Approved:
					name, text, ink = "circle-check", o.Approved, s.Palette.Success
				case Declined:
					name, text, ink = "circle-x", o.Declined, s.Palette.Danger
				}
				line := request.Range
				if request.Kind != "" {
					line = request.Kind + " · " + request.Range
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3))).Key(i)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					return s.Palette.SurfaceHover.Alpha(0.6 * unit(row.Hovered()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					display.Avatar(request.Name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8)))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(request.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(line).Style(s.FontSize(t.Rem(0.7)), s.SingleLine(true), s.MinWidth(0))
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					chip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
					chip.Children(func() {
						kit.Arrive(glyph(name, 12), s.Transform{Scale: 0.5}, 0).Key(name)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
					})
				})
			}
		})
	})
	return root
}
