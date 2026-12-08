package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateNavOptions tune a DateNav.
type DateNavOptions struct {
	// Unit is one step's size; a day when zero.
	Unit Unit
	// Previous, Next and Today are button copy.
	Previous, Next, Today string
}

// DateNav steps a date back, to today, or forward.
func DateNav(day *time.Time, o DateNavOptions) ui.Element {
	c := ui.Current()
	if day == nil || day.IsZero() || o.Unit < UnitDay || o.Unit > UnitYear {
		panic(fmt.Sprintf("datetime: DateNav needs a day and a known unit, not %d", o.Unit))
	}
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Today, "Today")
	t := c.Theme()
	loc := locale()
	now := c.Now()
	shown := *day
	write := func(skeleton string, x time.Time) string {
		return i18n.FormatDate(loc, x, i18n.DateOptions{Skeleton: skeleton})
	}
	start := shown.AddDate(0, 0, -((int(shown.Weekday()) - int(c.Region().FirstWeekday) + 7) % 7))
	epoch := time.Date(2000, 1, 2, 0, 0, 0, 0, shown.Location())
	title, index := write("yMMMEd", shown), days(epoch, shown)
	switch o.Unit {
	case UnitWeek:
		title, index = write("MMMd", start)+" – "+write("yMMMd", start.AddDate(0, 0, 6)), days(epoch, start)/7
	case UnitMonth:
		title, index = write("yMMMM", shown), monthIndex(shown)
	case UnitYear:
		title, index = write("y", shown), shown.Year()
	}
	step := func(n int) time.Time {
		switch o.Unit {
		case UnitWeek:
			return day.AddDate(0, 0, 7*n)
		case UnitMonth:
			return addMonths(*day, n)
		case UnitYear:
			return withYearMonth(*day, day.Year()+n, day.Month())
		}
		return day.AddDate(0, 0, n)
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center))
	move := func(to time.Time, event string) {
		*day = to
		root.SetChanged()
		kit.Log("DateNav", event)
	}
	return root.Children(func() {
		button.IconButton(o.Previous, "chevron-left", button.IconButtonOptions{}).OnClick(func() {
			move(step(-1), "previous")
		})
		// TODO(mygo 1.0): .MinWidth(t.Space(52)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.MinWidth(t.Space(52)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			kit.Slide(index, func() { ui.Text(title).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
		})
		button.IconButton(o.Next, "chevron-right", button.IconButtonOptions{}).OnClick(func() {
			move(step(1), "next")
		})
		button.Outline(o.Today).Disabled(sameDay(*day, now)).OnClick(func() {
			move(onDay(now, *day), "today")
		})
	})
}
