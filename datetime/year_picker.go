package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// YearPickerOptions tune a YearPicker.
type YearPickerOptions struct {
	// Previous and Next name the decade buttons.
	Previous, Next string
}

// YearPicker picks a year from a decade; decades slide.
func YearPicker(date *time.Time, o YearPickerOptions) ui.Element {
	c := ui.Current()
	if date == nil {
		panic("datetime: YearPicker needs a date")
	}
	def(&o.Previous, "Previous decade")
	def(&o.Next, "Next decade")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	decade := ui.Local(root, "decade", func() int { return date.Year() - (date.Year()%10+10)%10 })
	return root.Children(func() {
		loc := locale()
		year := func(y int) string {
			return i18n.FormatDate(loc, time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC), i18n.DateOptions{Skeleton: "y"})
		}
		back, ahead := head(year(*decade)+" – "+year(*decade+9), o.Previous, o.Next)
		back.OnClick(func() {
			*decade -= 10
		})
		ahead.OnClick(func() {
			*decade += 10
		})
		labels := make([]string, 12)
		for i := range labels {
			labels[i] = year(*decade - 1 + i)
		}
		kit.Slide(*decade, func() {
			tiles(labels, 3, func(i int, label string) {
				y := *decade - 1 + i
				// TODO(mygo 1.0): this handler changes *date, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				tile(label, date.Year() == y, i == 0 || i == 11).OnClick(func() {
					*date = withYearMonth(*date, y, date.Month())
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("YearPicker", "picked", "year", y)
				})
			})
		})
	})
}
