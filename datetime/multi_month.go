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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// held 跟宿主走；first 是左边那个月，cursor 是键盘走到的日子。
	held := dateState(date)
	first := ui.NewSignalFunc(monthOf(*date), func(a, b time.Time) bool { return a.Equal(b) })
	cursor := ui.NewSignalFunc(*date, func(a, b time.Time) bool { return a.Equal(b) })
	// follow 把走到两个月外的游标带回来：左边越过就左移，右边越过就右移。
	follow := func(d time.Time) {
		cursor.Set(d)
		at := monthIndex(d)
		if at < monthIndex(first.Peek()) {
			first.Set(monthOf(d))
		} else if at > monthIndex(first.Peek())+1 {
			first.Set(addMonths(monthOf(d), -1))
		}
	}
	root.Children(func() {
		back, ahead := head(func() string {
			loc := locale()
			return i18n.FormatDate(loc, first.Get(), i18n.DateOptions{Skeleton: "yMMMM"}) + " – " +
				i18n.FormatDate(loc, addMonths(first.Get(), 1), i18n.DateOptions{Skeleton: "yMMMM"})
		}, o.Previous, o.Next)
		// 翻月按钮自带一声 Tap，OnClick 是单槽，宿主挂动作就用 kit.Click 补回来。
		kit.Click(back, sound.Tap, func() {
			first.Set(addMonths(first.Peek(), -1))
			cursor.Set(first.Peek())
		})
		kit.Click(ahead, sound.Tap, func() {
			first.Set(addMonths(first.Peek(), 1))
			cursor.Set(first.Peek())
		})
		// 两个月是同一批格子，各自读 first 往前挪：换月只换日子，格子不重建。
		ui.Row().Style(s.Gap(t.Space(4))).Children(func() {
			for i := range 2 {
				shift := i
				grid(func() time.Time { return addMonths(monthOf(first.Get()), shift) }, cursor.Get, false,
					ui.NewSignal(time.Time{}), func(d time.Time) look {
						return look{chosen: func() bool {
							return d.Month() == addMonths(first.Get(), shift).Month() && sameDay(d, held.Get())
						}}
					}, func(day time.Time) {
						held.Set(onDay(day, held.Peek()))
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("MultiMonth", "picked", "day", day.Day())
					}, follow)
			}
		})
	})
	return root
}
