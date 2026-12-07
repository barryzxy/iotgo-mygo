package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeCalendarOptions tune a RangeCalendar.
type RangeCalendarOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// RangeCalendar picks start then end, previewing the range.
func RangeCalendar(start, end *time.Time, o RangeCalendarOptions) ui.Element {
	c := ui.Current()
	if start == nil || end == nil || dayBefore(*end, *start) {
		panic("datetime: RangeCalendar needs a start on or before its end")
	}
	def(&o.Previous, "Previous month")
	def(&o.Next, "Next month")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cursor := ui.Local(root, "cursor", func() time.Time { return *start })
	picking := ui.Local(root, "picking", func() bool { return false })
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
		lo, hi := *start, *end
		// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
		if *picking && !hover.IsZero() {
			lo, hi = *start, *hover
			if hi.Before(lo) {
				lo, hi = hi, lo
			}
		}
		day, over := grid(monthOf(*cursor), cursor, false, func(d time.Time) look {
			edge := sameDay(d, lo) || sameDay(d, hi)
			return look{chosen: edge, band: !edge && d.After(lo) && d.Before(hi)}
		})
		if !sameDay(over, *hover) || over.IsZero() != hover.IsZero() {
			*hover = over
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
			c.AnimationFrame()
		}
		if day.IsZero() {
			return
		}
		if !*picking {
			*start, *end, *picking = onDay(day, *start), onDay(day, *end), true
		} else if dayBefore(day, *start) {
			*start, *picking = onDay(day, *start), false
		} else {
			*end, *picking = onDay(day, *end), false
		}
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("RangeCalendar", "picked", "picking", *picking)
	})
}
