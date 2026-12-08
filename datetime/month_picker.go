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
	t := c.Theme()
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	year := ui.NewSignal(date.Year())
	return root.Children(func() {
		loc := locale()
		shown := time.Date(*year, 1, 1, 0, 0, 0, 0, time.UTC)
		back, ahead := head(i18n.FormatDate(loc, shown, i18n.DateOptions{Skeleton: "y"}), o.Previous, o.Next)
		back.OnClick(func() {
			(*year)--
		})
		ahead.OnClick(func() {
			(*year)++
		})
		names := i18n.Months(loc, i18n.Abbreviated, true)
		kit.Slide(*year, func() {
			tiles(names[:], 3, func(i int, name string) {
				mo := time.Month(i + 1)
				tile(name, date.Year() == *year && date.Month() == mo, false).OnClick(func() {
					*date = withYearMonth(*date, *year, mo)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("MonthPicker", "picked", "month", i+1)
				})
			})
		})
	})
}
