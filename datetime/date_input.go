package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// DateInput is a field opening MyGo's calendar; it rises in.
func DateInput(c *ui.Context, label string, date *time.Time) ui.Element {
	if label == "" || date == nil {
		panic("datetime: DateInput needs a label and a date")
	}
	t := c.Theme()
	root := kit.Arrive(ui.Column(c).AlignSelf(ui.Start), ui.Pose{Y: t.Space(2), Fade: 1}, 0)
	return root.Children(func() {
		ui.Field(c, label, func() {
			if kit.Changed(ui.DateInput(c, date), sound.Select) {
				root.SetChanged()
				kit.Log("DateInput", "picked")
			}
		})
	})
}
