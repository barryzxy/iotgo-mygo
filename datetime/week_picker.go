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
	t := ui.Untrack(c.Theme)
	first := c.Region().Peek().FirstWeekday
	startOf := func(d time.Time) time.Time {
		d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		return d.AddDate(0, 0, -((int(d.Weekday()) - int(first) + 7) % 7))
	}
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// held 跟宿主走；cursor 是看哪个月，hover 是指针落在哪一周。
	held := dateState(week)
	cursor := ui.NewSignalFunc(*week, func(a, b time.Time) bool { return a.Equal(b) })
	hover := ui.NewSignal(time.Time{})
	root.Children(func() {
		back, ahead := head(func() string {
			return i18n.FormatDate(locale(), monthOf(cursor.Get()), i18n.DateOptions{Skeleton: "yMMMM"})
		}, o.Previous, o.Next)
		kit.Click(back, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), -1)) })
		kit.Click(ahead, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), 1)) })
		grid(func() time.Time { return monthOf(cursor.Get()) }, cursor.Get, false, hover, func(d time.Time) look {
			return look{
				chosen: func() bool { return sameDay(startOf(d), startOf(held.Get())) },
				band: func() bool {
					// Get 才订阅：指针换一周，预览带跟着换。
					h := hover.Get()
					return !h.IsZero() && sameDay(startOf(d), startOf(h))
				},
			}
		}, func(day time.Time) {
			held.Set(startOf(day))
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("WeekPicker", "picked")
		}, func(d time.Time) { cursor.Set(d) })
	})
	return root
}
