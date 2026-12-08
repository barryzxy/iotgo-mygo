package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateTimePickerOptions tune a DateTimePicker.
type DateTimePickerOptions struct {
	// Date and Time name the two inputs.
	Date, Time string
}

// DateTimePicker edits one moment's date and time; it rises in.
func DateTimePicker(label string, at *time.Time, o DateTimePickerOptions) ui.Element {
	c := ui.Current()
	if label == "" || at == nil {
		panic("datetime: DateTimePicker needs a label and a time")
	}
	def(&o.Date, "Date")
	def(&o.Time, "Time")
	t := c.Theme()
	root := kit.Arrive(ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			day := ui.DateInput(at).Label(o.Date)
			clock := ui.TimeInput(at).Label(o.Time)
			if kit.Changed(day, sound.Select) || kit.Changed(clock, sound.Select) {
				root.SetChanged()
				kit.Log("DateTimePicker", "changed")
			}
		})
	})
}
