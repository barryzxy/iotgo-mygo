package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MultiMonthOptions tune a MultiMonth.
type MultiMonthOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// MultiMonth picks a day from two months side by side.
func MultiMonth(date *time.Time, o MultiMonthOptions) ui.Element {
	c := ui.Current()
	if date == nil {
		panic("datetime: MultiMonth needs a date")
	}
	def(&o.Previous, "Previous month")
	def(&o.Next, "Next month")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cursor := ui.Local(root, "cursor", func() time.Time { return *date })
	first := ui.Local(root, "first", func() time.Time { return monthOf(*date) })
	return root.Children(func() {
		loc := locale()
		title := i18n.FormatDate(loc, *first, i18n.DateOptions{Skeleton: "yMMMM"}) + " – " +
			i18n.FormatDate(loc, addMonths(*first, 1), i18n.DateOptions{Skeleton: "yMMMM"})
		back, ahead := head(title, o.Previous, o.Next)
		back.OnClick(func() {
			*first = addMonths(*first, -1)
			*cursor = *first
		})
		ahead.OnClick(func() {
			*first = addMonths(*first, 1)
			*cursor = *first
		})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(4))).Children(func() {
			for i := range 2 {
				m := addMonths(*first, i)
				day, _ := grid(m, cursor, false, func(d time.Time) look {
					return look{chosen: sameDay(d, *date) && d.Month() == m.Month()}
				})
				if !day.IsZero() {
					*date = onDay(day, *date)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("MultiMonth", "picked", "day", day.Day())
				}
			}
		})
		// Keys moving past the two months bring the view along.
		if at := monthIndex(*cursor); at < monthIndex(*first) {
			*first = monthOf(*cursor)
		} else if at > monthIndex(*first)+1 {
			*first = addMonths(monthOf(*cursor), -1)
		}
	})
}
