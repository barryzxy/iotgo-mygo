package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DurationPickerOptions tune a DurationPicker.
type DurationPickerOptions struct {
	// MaxHours caps hours, 23 when zero; Step steps minutes, 5.
	MaxHours, Step int
	// Hours and Minutes name the steppers; the formats write them.
	Hours, Minutes, HourFormat, MinuteFormat string
}

// DurationPicker sets hours and minutes with two steppers.
func DurationPicker(label string, d *time.Duration, o DurationPickerOptions) ui.Element {
	c := ui.Current()
	if o.MaxHours == 0 {
		o.MaxHours = 23
	}
	if o.Step == 0 {
		o.Step = 5
	}
	def(&o.Hours, "Hours")
	def(&o.Minutes, "Minutes")
	def(&o.HourFormat, "%.0f h")
	def(&o.MinuteFormat, "%.0f min")
	step := time.Duration(o.Step) * time.Minute
	if label == "" || d == nil || o.MaxHours < 0 || o.Step < 1 || 60%o.Step != 0 || *d < 0 ||
		*d > time.Duration(o.MaxHours)*time.Hour+time.Hour-step || *d%step != 0 {
		panic(fmt.Sprintf("datetime: DurationPicker %q needs a duration on a %v step", label, step))
	}
	t := c.Theme()
	h, m := float64(*d/time.Hour), float64(*d%time.Hour/time.Minute)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3))).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		a := choice.Stepper(o.Hours, &h, 0, float64(o.MaxHours), 1, choice.StepperOptions{Format: o.HourFormat}).Changed()
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		b := choice.Stepper(o.Minutes, &m, 0, float64(60-o.Step), float64(o.Step),
			choice.StepperOptions{Format: o.MinuteFormat}).Changed()
		if a || b {
			*d = time.Duration(h)*time.Hour + time.Duration(m)*time.Minute
			root.SetChanged()
			kit.Log("DurationPicker", "changed", "minutes", int(d.Minutes()))
		}
	})
}
