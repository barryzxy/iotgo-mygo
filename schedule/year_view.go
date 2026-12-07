package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// YearViewOptions name the months and weekdays; Now overrides the clock.
type YearViewOptions struct {
	Weekdays [7]string
	Months   [12]string
	Now      time.Time
}

// YearView shows twelve mini months; today is ringed.
func YearView(year int, o YearViewOptions) ui.Element {
	c := ui.Current()
	if year < 1 {
		panic("schedule: YearView needs a year")
	}
	if o.Weekdays == [7]string{} {
		o.Weekdays = [7]string{"S", "M", "T", "W", "T", "F", "S"}
	}
	if o.Months == [12]string{} {
		o.Months = [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	}
	now := o.Now
	if now.IsZero() {
		now = c.Now()
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(4, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for month := time.January; month <= time.December; month++ {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(int(month))
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel := kit.Card().Style(s.Gap(t.Space(1)), s.Padding(t.Space(2)))
			current := now.Year() == year && now.Month() == month
			kit.Stagger(root, panel, int(month)-1).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(current))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Months[month-1]).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(current))))
				ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Width(s.Fill)).Children(func() {
					for _, day := range o.Weekdays {
						// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Height(t.Space(4)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(day).Style(s.FontSize(t.Rem(0.5)), s.FontWeight(s.Bold))
						})
					}
					first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
					for range int(first.Weekday()) {
						// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Height(t.Space(4)))
					}
					days := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
					for day := 1; day <= days; day++ {
						today := current && now.Day() == day
						weekend := (int(first.Weekday())+day-1)%7 == 0 || (int(first.Weekday())+day-1)%7 == 6
						ink := s.Palette.Text
						if weekend {
							ink = s.Palette.TextMuted
						}
						if today {
							ink = s.Palette.AccentText
						}
						// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Height(t.Space(4)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(unit(today))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Size(t.Space(4), t.Space(4)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(unit(today)))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(fmt.Sprint(day)).Style(s.FontSize(t.Rem(0.5)), s.TextColor(ink))
							})
						})
					}
				})
			})
		}
	})
	return root
}
