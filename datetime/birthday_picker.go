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
	t := c.Theme()
	months := i18n.Months(locale(), i18n.Wide, true)
	dayNames, years := numbers(1, daysIn(*date)), numbers(last, first)
	day, month, year := strconv.Itoa(date.Day()), months[date.Month()-1], strconv.Itoa(date.Year())
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("day")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed := choice.Dropdown(o.Day, dayNames, &day).Changed()
		c.Key("month")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed = choice.Dropdown(o.Month, months[:], &month).Changed() || changed
		c.Key("year")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed = choice.Dropdown(o.Year, years, &year).Changed() || changed
		if changed {
			d := slices.Index(dayNames, day) + 1
			*date = withYearMonth(date.AddDate(0, 0, d-date.Day()), last-slices.Index(years, year),
				time.Month(slices.Index(months[:], month)+1))
			root.SetChanged()
			kit.Log("BirthdayPicker", "picked")
		}
	})
}
