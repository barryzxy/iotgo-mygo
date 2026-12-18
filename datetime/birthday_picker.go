package datetime

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BirthdayPickerOptions tune a BirthdayPicker.
type BirthdayPickerOptions struct {
	// Years counts back from this year; 120 when zero.
	Years int
	// Day, Month and Year name the three selects.
	Day, Month, Year string
}

// BirthdayPicker is day, month and year selects.
func BirthdayPicker(label string, date *time.Time, o BirthdayPickerOptions) ui.Element {
	c := ui.Current()
	if o.Years == 0 {
		o.Years = 120
	}
	def(&o.Day, "Day")
	def(&o.Month, "Month")
	def(&o.Year, "Year")
	last := c.Now().Year()
	first := last - o.Years + 1
	if label == "" || date == nil || o.Years < 1 || date.Year() < first || date.Year() > last {
		panic(fmt.Sprintf("datetime: BirthdayPicker %q needs a date from %d to %d", label, first, last))
	}
	t := ui.Untrack(c.Theme)
	months := i18n.Months(locale(), i18n.Wide, true)
	years := numbers(last, first)
	day, month, year := strconv.Itoa(date.Day()), months[date.Month()-1], strconv.Itoa(date.Year())
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	held := dateState(date)
	// 日期镜像变化时三格也要接回；同样天数的月份互换不会重装日下拉，不能只等天数变化。
	ui.Watch(held.Get, func(d, _ time.Time) {
		day, month, year = strconv.Itoa(d.Day()), months[d.Month()-1], strconv.Itoa(d.Year())
	})
	// 三个下拉各写自己那格，任一改动都从三格重新拼出日期；日子超了当月
	// 的天数就压到月末，不然 2 月会拿到 31。通报来的时候下拉刚写完自己的
	// 信号，三格还是镜像过来的上一档，所以拼日期的活推到下一拍再做，
	// 和 data/density_switch 同一口径。
	apply := func() {
		c := ui.Current()
		c.After(0, func() {
			mo := int(slices.Index(months[:], month)) + 1
			y := last - slices.Index(years, year)
			d, err := strconv.Atoi(day)
			if err != nil || d < 1 {
				d = 1
			}
			if limit := daysIn(time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, time.Local)); d > limit {
				d = limit
			}
			cur := held.Peek()
			held.Set(time.Date(y, time.Month(mo), d, cur.Hour(), cur.Minute(), cur.Second(), cur.Nanosecond(), cur.Location()))
			// 日期先落回宿主再通知，宿主的联动回调才不会读到上一轮生日。
			ui.Flush()
			root.SetChanged()
			kit.Log("BirthdayPicker", "picked")
		})
	}
	root.Children(func() {
		choice.Dropdown(o.Month, months[:], &month).Key("month").OnChange(apply)
		choice.Dropdown(o.Year, years, &year).Key("year").OnChange(apply)
		// 一月的日子数随月份变，天数换了就从 1 重排这一格。
		ui.DynamicOn(func() int { return daysIn(held.Get()) }, func(n int) {
			if atoi, err := strconv.Atoi(day); err != nil || atoi > n {
				day = strconv.Itoa(n)
			}
			choice.Dropdown(o.Day, numbers(1, n), &day).Key("day").OnChange(apply)
		})
	})
	return root
}
