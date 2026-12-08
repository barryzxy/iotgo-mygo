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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	// held 跟宿主指针走，year 是翻到哪一年。
	held := dateState(date)
	year := ui.NewSignal(date.Year())
	root.Children(func() {
		back, ahead := head(func() string {
			return i18n.FormatDate(locale(), time.Date(year.Get(), 1, 1, 0, 0, 0, 0, time.UTC), i18n.DateOptions{Skeleton: "y"})
		}, o.Previous, o.Next)
		kit.Click(back, sound.Tap, func() { year.Set(year.Peek() - 1) })
		kit.Click(ahead, sound.Tap, func() { year.Set(year.Peek() + 1) })
		labels := make([]string, 4)
		for i := range labels {
			labels[i] = fmt.Sprintf(o.Format, i+1)
		}
		kit.Slide(year.Get, func() {
			y := year.Peek()
			tiles(labels, 4, func(q int, label string) {
				tile(label, func() bool {
					d := held.Get()
					return d.Year() == y && (int(d.Month())-1)/3 == q
				}, false).OnClick(func() {
					d := held.Peek()
					held.Set(onDay(time.Date(y, time.Month(q*3+1), 1, 0, 0, 0, 0, d.Location()), d))
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("QuarterPicker", "picked", "quarter", q+1)
				})
			})
		})
	})
	return root
}
