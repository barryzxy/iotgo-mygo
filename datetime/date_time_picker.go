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
	t := ui.Untrack(c.Theme)
	root := kit.Arrive(ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))), s.Transform{Y: t.Space(2)}, 0)
	// 日期和时间共用一个宿主时刻：两个输入都读同一份信号，改动都落回指针。
	held := dateState(at)
	log := func() {
		root.SetChanged()
		kit.Log("DateTimePicker", "changed")
	}
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			kit.Change(ui.DateInput(held).Label(o.Date), sound.Select, log)
			kit.Change(ui.TimeInput(held).Label(o.Time), sound.Select, log)
		})
	})
}
