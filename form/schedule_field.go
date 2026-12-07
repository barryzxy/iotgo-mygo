package form

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScheduleFieldOptions tune a ScheduleField.
type ScheduleFieldOptions struct {
	// Date and Time name the two inputs.
	Date, Time string
}

// ScheduleField edits the date and the time of one moment.
func ScheduleField(label string, at *time.Time, o ScheduleFieldOptions) ui.Element {
	c := ui.Current()
	if label == "" || at == nil {
		panic("form: ScheduleField needs a label and a time")
	}
	def(&o.Date, "Date")
	def(&o.Time, "Time")
	t := c.Theme()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				day := ui.DateInput(at).Label(o.Date)
				clock := ui.TimeInput(at).Label(o.Time)
				if kit.Changed(day, sound.Select) || kit.Changed(clock, sound.Select) {
					root.SetChanged()
					kit.Log("ScheduleField", "changed")
				}
			})
		})
	})
}
