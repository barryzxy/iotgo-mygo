package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeekPickerOptions tune a WeekPicker.
type WeekPickerOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// WeekPicker picks a whole week; *week becomes its first day.
func WeekPicker(week *time.Time, o WeekPickerOptions) ui.Element {
	c := ui.Current()
	if week == nil {
		panic("datetime: WeekPicker needs a week")
	}
	def(&o.Previous, "Previous month")
	def(&o.Next, "Next month")
	t := c.Theme()
	first := c.Region().FirstWeekday
	startOf := func(d time.Time) time.Time {
		d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		return d.AddDate(0, 0, -((int(d.Weekday()) - int(first) + 7) % 7))
	}
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	cursor := ui.NewSignal(*week)
	hover := ui.NewSignal(time.Time{})
	return root.Children(func() {
		m := monthOf(*cursor)
		back, ahead := head(i18n.FormatDate(locale(), m, i18n.DateOptions{Skeleton: "yMMMM"}), o.Previous, o.Next)
		back.OnClick(func() {
			*cursor = addMonths(m, -1)
		})
		ahead.OnClick(func() {
			*cursor = addMonths(m, 1)
		})
		chosen := startOf(*week)
		day, over := grid(monthOf(*cursor), cursor, false, func(d time.Time) look {
			return look{chosen: sameDay(startOf(d), chosen), band: !hover.IsZero() && sameDay(startOf(d), startOf(*hover))}
		})
		if !sameDay(over, *hover) || over.IsZero() != hover.IsZero() {
			*hover = over
			c.AnimationFrame()
		}
		if !day.IsZero() {
			*week = startOf(day)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("WeekPicker", "picked")
		}
	})
}
