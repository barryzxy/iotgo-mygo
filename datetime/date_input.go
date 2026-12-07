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
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	root := kit.Arrive(ui.Column().Style(s.AlignSelf(s.Start)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.Field(label, func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			kit.Change(ui.DateInput(date), sound.Select, func() {
				root.SetChanged()
				kit.Log("DateInput", "picked")
			})
		})
	})
}
