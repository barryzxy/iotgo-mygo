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

// TimePickerOptions tune a TimePicker.
type TimePickerOptions struct {
	// Step is minutes between choices, dividing 60; 5 when zero.
	Step int
	// Hours, Minutes and Period name the wheels.
	Hours, Minutes, Period string
}

// TimePicker turns hour and minute wheels in the region's cycle.
func TimePicker(label string, at *time.Time, o TimePickerOptions) ui.Element {
	c := ui.Current()
	if o.Step == 0 {
		o.Step = 5
	}
	if label == "" || at == nil || o.Step < 1 || 60%o.Step != 0 {
		panic(fmt.Sprintf("datetime: TimePicker needs a label, a time and a step dividing 60, not %d", o.Step))
	}
	def(&o.Hours, "Hours")
	def(&o.Minutes, "Minutes")
	def(&o.Period, "AM or PM")
	t := c.Theme()
	h12 := twelve()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		hour, minute, period := at.Hour(), at.Minute()/o.Step, at.Hour()/12
		var hours []string
		if h12 {
			hour %= 12
			for h := range 12 {
				hours = append(hours, fmt.Sprint((h+11)%12+1))
			}
		} else {
			for h := range 24 {
				hours = append(hours, fmt.Sprintf("%02d", h))
			}
		}
		var mins []string
		for m := 0; m < 60; m += o.Step {
			mins = append(mins, fmt.Sprintf("%02d", m))
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			moved := choice.Wheel(o.Hours, hours, &hour).Changed()
			ui.Text(":").Style(s.FontWeight(s.Bold))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			moved = choice.Wheel(o.Minutes, mins, &minute).Changed() || moved
			if h12 {
				am, pm := i18n.DayPeriods(locale(), i18n.Abbreviated)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				moved = choice.Wheel(o.Period, []string{am, pm}, &period).Changed() || moved
				hour += 12 * period
			}
			if moved {
				*at = time.Date(at.Year(), at.Month(), at.Day(), hour, minute*o.Step, 0, 0, at.Location())
				root.SetChanged()
				kit.Log("TimePicker", "changed")
			}
		})
	})
}
