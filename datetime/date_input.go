package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateInput is a field opening MyGo's calendar; it rises in.
func DateInput(label string, date *time.Time) ui.Element {
	c := ui.Current()
	if label == "" || date == nil {
		panic("datetime: DateInput needs a label and a date")
	}
	t := c.Theme()
	root := kit.Arrive(ui.Column().Style(s.AlignSelf(s.Start)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.Field(label, func() {
			kit.Change(ui.DateInput(date), sound.Select, func() {
				root.SetChanged()
				kit.Log("DateInput", "picked")
			})
		})
	})
}
