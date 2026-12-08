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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(4, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for month := time.January; month <= time.December; month++ {
			panel := kit.Card().Style(s.Gap(t.Space(1)), s.Padding(t.Space(2))).Key(int(month))
			// Today is decided when the year is assembled, as the twelve months are:
			// nothing here moves on its own, so no clock is armed to redraw a ring
			// that only changes at midnight.
			current := now.Year() == year && now.Month() == month
			kit.Stagger(root, panel, int(month)-1).Children(func() {
				ui.Text(o.Months[month-1]).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(current))))
				ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Width(s.Fill)).Children(func() {
					for _, day := range o.Weekdays {
						ui.Box().Style(s.Height(t.Space(4)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							kit.Muted(day).Style(s.FontSize(t.Rem(0.5)), s.FontWeight(s.Bold))
						})
					}
					first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
					for range int(first.Weekday()) {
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
						ui.Box().Style(s.Height(t.Space(4)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(unit(today)))).Children(func() {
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
