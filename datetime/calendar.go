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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start))
	// held 跟着宿主指针走，cursor 是这个视图自己在看哪个月：
	// 翻月只挪 cursor，选中只换 held，两者都不重跑视图。
	held := dateState(date)
	cursor := ui.NewSignalFunc(*date, func(a, b time.Time) bool { return a.Equal(b) })
	root.Children(func() {
		back, ahead := head(func() string {
			return i18n.FormatDate(locale(), monthOf(cursor.Get()), i18n.DateOptions{Skeleton: "yMMMM"})
		}, o.Previous, o.Next)
		// 翻月按钮自带一声 Tap，OnClick 是单槽，宿主要挂自己的动作就
		// 用 kit.Click 把那声补回来，否则按钮的响就没了。
		kit.Click(back, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), -1)) })
		kit.Click(ahead, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), 1)) })
		// 格子不随月份重建，只读 cursor：换月后键盘焦点还在格子上。
		grid(func() time.Time { return monthOf(cursor.Get()) }, cursor.Get, false, ui.NewSignal(time.Time{}),
			func(d time.Time) look {
				return look{chosen: func() bool { return sameDay(d, held.Get()) }}
			}, func(day time.Time) {
				held.Set(onDay(day, held.Peek()))
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Calendar", "picked", "day", day.Day())
			}, func(d time.Time) { cursor.Set(d) })
	})
	return root
}
