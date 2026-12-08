package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthPickerOptions tune a MonthPicker.
type MonthPickerOptions struct {
	// Previous and Next name the year buttons.
	Previous, Next string
}

// MonthPicker picks a month from a year's twelve.
func MonthPicker(date *time.Time, o MonthPickerOptions) ui.Element {
	c := ui.Current()
	if date == nil {
		panic("datetime: MonthPicker needs a date")
	}
	def(&o.Previous, "Previous year")
	def(&o.Next, "Next year")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	// held 跟宿主指针走，year 是这个视图翻到哪一年。
	held := dateState(date)
	year := ui.NewSignal(date.Year())
	root.Children(func() {
		back, ahead := head(func() string {
			return i18n.FormatDate(locale(), time.Date(year.Get(), 1, 1, 0, 0, 0, 0, time.UTC), i18n.DateOptions{Skeleton: "y"})
		}, o.Previous, o.Next)
		kit.Click(back, sound.Tap, func() { year.Set(year.Peek() - 1) })
		kit.Click(ahead, sound.Tap, func() { year.Set(year.Peek() + 1) })
		names := i18n.Months(locale(), i18n.Abbreviated, true)
		// 换年换的是另一批名字，按年重建；同一年里选中只换色。
		kit.Slide(year.Get, func() {
			y := year.Peek()
			tiles(names[:], 3, func(i int, name string) {
				mo := time.Month(i + 1)
				tile(name, func() bool {
					d := held.Get()
					return d.Year() == y && d.Month() == mo
				}, false).OnClick(func() {
					held.Set(withYearMonth(held.Peek(), y, mo))
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("MonthPicker", "picked", "month", i+1)
				})
			})
		})
	})
	return root
}
