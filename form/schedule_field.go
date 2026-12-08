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
	t := ui.Untrack(c.Theme)
	moment := ptrTime(at)
	// Both inputs edit the one moment: the date keeps its time of day and the
	// clock keeps its day, so the pair holds a single value.
	changed := func() {
		sound.Play(sound.Select)
		kit.Log("ScheduleField", "changed")
	}
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.DateInput(moment).Label(o.Date).OnChange(changed)
				ui.TimeInput(moment).Label(o.Time).OnChange(changed)
			})
		})
	})
}
