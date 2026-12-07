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
	t := c.Theme()
	months := i18n.Months(locale(), i18n.Abbreviated, true)
	d, m, y := date.Day()-1, int(date.Month())-1, date.Year()-o.First
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("day")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed := choice.Wheel(o.Day, numbers(1, daysIn(*date)), &d).Changed()
		c.Key("month")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed = choice.Wheel(o.Month, months[:], &m).Changed() || changed
		c.Key("year")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed = choice.Wheel(o.Year, numbers(o.First, o.Last), &y).Changed() || changed
		if changed {
			*date = withYearMonth(date.AddDate(0, 0, d+1-date.Day()), o.First+y, time.Month(m+1))
			root.SetChanged()
			kit.Log("DateWheel", "turned")
		}
	})
}
