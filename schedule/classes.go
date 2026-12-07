package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClassSession is one weekly class.
type ClassSession struct {
	Name, Day, Start, End, Room string
}

// ClassesOptions name the timetable's days.
type ClassesOptions struct{ Days []string }

// Classes shows a weekly class timetable, one column per day.
func Classes(classes []ClassSession, o ClassesOptions) ui.Element {
	c := ui.Current()
	if len(classes) == 0 {
		panic("schedule: Classes needs classes")
	}
	if len(o.Days) == 0 {
		o.Days = []string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	}
	t := c.Theme()
	tint := map[string]int{}
	for _, class := range classes {
		if class.Name == "" || class.Day == "" || class.Start == "" || class.End == "" || class.Room == "" {
			panic(fmt.Sprintf("schedule: Classes has an invalid class %q", class.Name))
		}
		found := false
		for _, day := range o.Days {
			found = found || day == class.Day
		}
		if !found {
			panic(fmt.Sprintf("schedule: Classes class %q is on unknown day %q", class.Name, class.Day))
		}
		if _, ok := tint[class.Name]; !ok {
			tint[class.Name] = len(tint) % 4
		}
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Start)).Role(ui.RoleGroup)
	root.Children(func() {
		n := 0
		for d, day := range o.Days {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(d)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(day).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Padding(0, 0, t.Space(1), 0), s.BorderColor(s.Palette.
					Border), s.Width(s.Fill), s.BorderWidth(0, 0, 1, 0))
				for i, class := range classes {
					if class.Day != day {
						continue
					}
					ink := inks(t)[tint[class.Name]]
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)), s.Radius(t.Space(1.5)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					cell.Background(cell.AnimateColor("bg", ink.Alpha(0.12).Mix(ink.Alpha(0.22), unit(cell.Hovered())), ui.Snappy))
					cell.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: t.Space(0.75), H: r.H}, ink, 0) })
					// TODO(mygo 1.0): .TextColor(ink.Mix(t.Text, 0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Stagger(root, cell, n).Style(s.Overflow(s.Clip), s.TextColor(ink.Mix(t.Text, 0.4))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(class.Start + "–" + class.End).Style(s.FontSize(t.Rem(0.6)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(class.Name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							glyph("map-pin", 10)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(class.Room).Style(s.FontSize(t.Rem(0.6)), s.SingleLine(true), s.MinWidth(0))
						})
					})
					n++
				}
			})
		}
	})
	return root
}
