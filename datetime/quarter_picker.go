package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuarterPickerOptions tune a QuarterPicker.
type QuarterPickerOptions struct {
	// Previous and Next name the year buttons; Format writes "Q%d".
	Previous, Next, Format string
}

// QuarterPicker picks a quarter; *date becomes its first day.
func QuarterPicker(date *time.Time, o QuarterPickerOptions) ui.Element {
	c := ui.Current()
	if date == nil {
		panic("datetime: QuarterPicker needs a date")
	}
	def(&o.Previous, "Previous year")
	def(&o.Next, "Next year")
	def(&o.Format, "Q%d")
	t := c.Theme()
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	year := ui.NewSignal(date.Year())
	return root.Children(func() {
		shown := time.Date(*year, 1, 1, 0, 0, 0, 0, time.UTC)
		back, ahead := head(i18n.FormatDate(locale(), shown, i18n.DateOptions{Skeleton: "y"}), o.Previous, o.Next)
		back.OnClick(func() {
			(*year)--
		})
		ahead.OnClick(func() {
			(*year)++
		})
		labels := make([]string, 4)
		for i := range labels {
			labels[i] = fmt.Sprintf(o.Format, i+1)
		}
		kit.Slide(*year, func() {
			tiles(labels, 4, func(q int, label string) {
				chosen := date.Year() == *year && (int(date.Month())-1)/3 == q
				tile(label, chosen, false).OnClick(func() {
					*date = onDay(time.Date(*year, time.Month(q*3+1), 1, 0, 0, 0, 0, date.Location()), *date)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("QuarterPicker", "picked", "quarter", q+1)
				})
			})
		})
	})
}
