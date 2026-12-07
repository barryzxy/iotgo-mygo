package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalendarOptions tune a Calendar.
type CalendarOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// Calendar picks a day; months slide as they change.
func Calendar(date *time.Time, o CalendarOptions) ui.Element {
	c := ui.Current()
	if date == nil {
		panic("datetime: Calendar needs a date")
	}
	def(&o.Previous, "Previous month")
	def(&o.Next, "Next month")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cursor := ui.Local(root, "cursor", func() time.Time { return *date })
	return root.Children(func() {
		m := monthOf(*cursor)
		back, ahead := head(i18n.FormatDate(locale(), m, i18n.DateOptions{Skeleton: "yMMMM"}), o.Previous, o.Next)
		back.OnClick(func() {
			*cursor = addMonths(m, -1)
		})
		ahead.OnClick(func() {
			*cursor = addMonths(m, 1)
		})
		m = monthOf(*cursor)
		day, _ := grid(m, cursor, false, func(d time.Time) look { return look{chosen: sameDay(d, *date)} })
		if !day.IsZero() {
			*date = onDay(day, *date)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("Calendar", "picked", "day", day.Day())
		}
	})
}
