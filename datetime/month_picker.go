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
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	year := ui.Local(root, "year", func() int { return date.Year() })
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
				// TODO(mygo 1.0): this handler changes *date, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
