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
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	decade := ui.NewSignal(date.Year() - (date.Year()%10+10)%10)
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
