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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)), s.Width(t.Space(72)))
	// held 跟宿主指针走，decade 是翻到哪个十年。
	held := dateState(date)
	decade := ui.NewSignal(date.Year() - (date.Year()%10+10)%10)
	root.Children(func() {
		year := func(y int) string {
			return i18n.FormatDate(locale(), time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC), i18n.DateOptions{Skeleton: "y"})
		}
		back, ahead := head(func() string {
			return year(decade.Get()) + " – " + year(decade.Get()+9)
		}, o.Previous, o.Next)
		kit.Click(back, sound.Tap, func() { decade.Set(decade.Peek() - 10) })
		kit.Click(ahead, sound.Tap, func() { decade.Set(decade.Peek() + 10) })
		// 换十年换的是另一批年份，按十年重建；同年份里选中只换色。
		kit.Slide(decade.Get, func() {
			base := decade.Peek()
			labels := make([]string, 12)
			for i := range labels {
				labels[i] = year(base - 1 + i)
			}
			tiles(labels, 3, func(i int, label string) {
				y := base - 1 + i
				tile(label, func() bool { return held.Get().Year() == y }, i == 0 || i == 11).OnClick(func() {
					d := held.Peek()
					held.Set(withYearMonth(d, y, d.Month()))
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("YearPicker", "picked", "year", y)
				})
			})
		})
	})
	return root
}
