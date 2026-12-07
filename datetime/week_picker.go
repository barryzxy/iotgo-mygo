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
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cursor := ui.Local(root, "cursor", func() time.Time { return *week })
	hover := ui.Local(root, "hover", func() time.Time { return time.Time{} })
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
			// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
			return look{chosen: sameDay(startOf(d), chosen), band: !hover.IsZero() && sameDay(startOf(d), startOf(*hover))}
		})
		if !sameDay(over, *hover) || over.IsZero() != hover.IsZero() {
			*hover = over
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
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
