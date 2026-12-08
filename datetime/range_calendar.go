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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// 两个端点各跟宿主指针走；选第二个点之前，右端跟着指针下的日子预览。
	lo, hi := dateState(start), dateState(end)
	cursor := ui.NewSignalFunc(*start, func(a, b time.Time) bool { return a.Equal(b) })
	picking := ui.NewSignal(false)
	hover := ui.NewSignal(time.Time{})
	span := func() (time.Time, time.Time) {
		a, b := lo.Get(), hi.Get()
		if picking.Get() {
			// 读 Get 不读 Peek：预览带要跟着指针下的日子重算，Peek 不会订阅。
			if h := hover.Get(); !h.IsZero() {
				b = h
			}
		}
		if b.Before(a) {
			a, b = b, a
		}
		return a, b
	}
	root.Children(func() {
		back, ahead := head(func() string {
			return i18n.FormatDate(locale(), monthOf(cursor.Get()), i18n.DateOptions{Skeleton: "yMMMM"})
		}, o.Previous, o.Next)
		kit.Click(back, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), -1)) })
		kit.Click(ahead, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), 1)) })
		grid(func() time.Time { return monthOf(cursor.Get()) }, cursor.Get, false, hover, func(d time.Time) look {
			return look{
				chosen: func() bool { a, b := span(); return sameDay(d, a) || sameDay(d, b) },
				band: func() bool {
					a, b := span()
					return !sameDay(d, a) && !sameDay(d, b) && d.After(a) && d.Before(b)
				},
			}
		}, func(day time.Time) {
			switch {
			case !picking.Peek():
				lo.Set(onDay(day, lo.Peek()))
				hi.Set(onDay(day, hi.Peek()))
				picking.Set(true)
			case dayBefore(day, lo.Peek()):
				lo.Set(onDay(day, lo.Peek()))
				picking.Set(false)
			default:
				hi.Set(onDay(day, hi.Peek()))
				picking.Set(false)
			}
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("RangeCalendar", "picked", "picking", picking.Peek())
		}, func(d time.Time) { cursor.Set(d) })
	})
	return root
}
