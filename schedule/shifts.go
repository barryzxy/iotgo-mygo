package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shift is one staff shift; Role is optional.
type Shift struct {
	Name, Role, Day, Start, End string
}

// ShiftsOptions word the roster.
type ShiftsOptions struct{ Title string }

// Shifts shows staff shifts grouped by day.
func Shifts(shifts []Shift, o ShiftsOptions) ui.Element {
	c := ui.Current()
	if len(shifts) == 0 {
		panic("schedule: Shifts needs shifts")
	}
	def(&o.Title, "Shifts")
	t := c.Theme()
	var days []string
	byDay := map[string][]int{}
	for i, shift := range shifts {
		if shift.Name == "" || shift.Day == "" || shift.Start == "" || shift.End == "" {
			panic(fmt.Sprintf("schedule: Shifts has an invalid shift for %q", shift.Name))
		}
		if _, ok := byDay[shift.Day]; !ok {
			days = append(days, shift.Day)
		}
		byDay[shift.Day] = append(byDay[shift.Day], i)
	}
	root := card()
	root.Children(func() {
		kit.CardHead("briefcase", o.Title, func() { kit.Chip(fmt.Sprint(len(shifts)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0, t.Space(2), 0))
		list.Children(func() {
			for _, day := range days {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("day." + day)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(day).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(2), t.Space(3), t.Space(1), t.Space(3)))
				for _, i := range byDay[day] {
					shift := shifts[i]
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6*unit(row.Hovered())), ui.Snappy))
					kit.Stagger(list, row, i).Children(func() {
						display.Avatar(shift.Name, nil).Size(t.Space(8), t.Space(8))
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(shift.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
							if shift.Role != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(shift.Role).Style(s.FontSize(t.Rem(0.7)), s.SingleLine(true), s.MinWidth(0))
							}
						})
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
							Accent.Alpha(0.1)), s.TextColor(s.Palette.
							Accent)).Children(func() {
							glyph("clock", 12)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(shift.Start+"–"+shift.End).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
						})
					})
				}
			}
		})
	})
	return root
}
