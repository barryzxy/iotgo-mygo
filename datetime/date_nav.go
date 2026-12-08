package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := ui.Untrack(c.Theme)
	loc := locale()
	now := c.Now()
	first := int(c.Region().Peek().FirstWeekday)
	epoch := time.Date(2000, 1, 2, 0, 0, 0, 0, day.Location())
	held := dateState(day)
	write := func(skeleton string, x time.Time) string {
		return i18n.FormatDate(loc, x, i18n.DateOptions{Skeleton: skeleton})
	}
	weekStart := func(at time.Time) time.Time {
		return at.AddDate(0, 0, -((int(at.Weekday()) - first + 7) % 7))
	}
	// 标题和滑动序号都从信号读：点一下换一天，视图不必重跑。
	title := func() string {
		at := held.Get()
		switch o.Unit {
		case UnitWeek:
			start := weekStart(at)
			return write("MMMd", start) + " – " + write("yMMMd", start.AddDate(0, 0, 6))
		case UnitMonth:
			return write("yMMMM", at)
		case UnitYear:
			return write("y", at)
		}
		return write("yMMMEd", at)
	}
	index := func() int {
		at := held.Get()
		switch o.Unit {
		case UnitWeek:
			return days(epoch, weekStart(at)) / 7
		case UnitMonth:
			return monthIndex(at)
		case UnitYear:
			return at.Year()
		}
		return days(epoch, at)
	}
	step := func(n int) time.Time {
		at := held.Peek()
		switch o.Unit {
		case UnitWeek:
			return at.AddDate(0, 0, 7*n)
		case UnitMonth:
			return addMonths(at, n)
		case UnitYear:
			return withYearMonth(at, at.Year()+n, at.Month())
		}
		return at.AddDate(0, 0, n)
	}
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center))
	move := func(to time.Time, event string) {
		held.Set(to)
		root.SetChanged()
		kit.Log("DateNav", event)
	}
	return root.Children(func() {
		// 按钮自带一声 Tap，OnClick 是单槽，宿主挂动作就用 kit.Click 补回来。
		kit.Click(button.IconButton(o.Previous, "chevron-left", button.IconButtonOptions{}), sound.Tap, func() {
			move(step(-1), "previous")
		})
		ui.Box().Style(s.MinWidth(t.Space(52)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			kit.Slide(index, func() { ui.Text(title).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
		})
		kit.Click(button.IconButton(o.Next, "chevron-right", button.IconButtonOptions{}), sound.Tap, func() {
			move(step(1), "next")
		})
		kit.Click(button.Outline(o.Today).Disabled(func() bool { return sameDay(held.Get(), now) }), sound.Tap, func() {
			move(onDay(now, held.Peek()), "today")
		})
	})
}
