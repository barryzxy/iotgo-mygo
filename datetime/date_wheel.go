package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateWheelOptions tune a DateWheel.
type DateWheelOptions struct {
	// First and Last bound the years; 100 back, 10 ahead.
	First, Last int
	// Day, Month and Year name the three wheels.
	Day, Month, Year string
}

// DateWheel is day, month and year wheels that snap.
func DateWheel(label string, date *time.Time, o DateWheelOptions) ui.Element {
	c := ui.Current()
	if o.First == 0 && o.Last == 0 {
		now := c.Now().Year()
		o.First, o.Last = now-100, now+10
	}
	def(&o.Day, "Day")
	def(&o.Month, "Month")
	def(&o.Year, "Year")
	if label == "" || date == nil || o.First > o.Last || date.Year() < o.First || date.Year() > o.Last {
		panic(fmt.Sprintf("datetime: DateWheel %q needs a date from %d to %d", label, o.First, o.Last))
	}
	t := ui.Untrack(c.Theme)
	months := i18n.Months(locale(), i18n.Abbreviated, true)
	held := dateState(date)
	d, m, y := date.Day()-1, int(date.Month())-1, date.Year()-o.First
	// 日轮的格数跟着年月走：换月换年才重排，日轮自己转不重排（焦点留得住）。
	turned, gen := y*100+m, ui.NewSignal(0)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	// 三个轮子各存自己的下标，选完再合成一个时刻写回宿主。轮子直接写指针，
	// 通报来时已是新值，不必再延后一拍。
	apply := func() {
		at := held.Peek()
		mo := time.Month(m + 1)
		first := time.Date(o.First+y, mo, 1, at.Hour(), at.Minute(), at.Second(), at.Nanosecond(), at.Location())
		day := min(d+1, daysIn(first))
		held.Set(time.Date(o.First+y, mo, day, at.Hour(), at.Minute(), at.Second(), at.Nanosecond(), at.Location()))
		if k := y*100 + m; k != turned {
			turned = k
			gen.Set(gen.Peek() + 1)
		}
		root.SetChanged()
		kit.Log("DateWheel", "turned")
	}
	return root.Children(func() {
		// 换到二月只剩 28 格：先夹住已选的那天再建。
		ui.DynamicOn(gen.Get, func(int) {
			at := held.Peek()
			n := daysIn(time.Date(o.First+y, time.Month(m+1), 1, 0, 0, 0, 0, at.Location()))
			d = min(d, n-1)
			choice.Wheel(o.Day, numbers(1, n), &d).Key("day").OnChange(apply)
		})
		choice.Wheel(o.Month, months[:], &m).Key("month").OnChange(apply)
		choice.Wheel(o.Year, numbers(o.First, o.Last), &y).Key("year").OnChange(apply)
	})
}
