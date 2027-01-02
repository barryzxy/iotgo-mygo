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

// Hours hold one day's opening and closing times.
type Hours struct {
	Open     bool
	From, To time.Duration
}

// BusinessHoursOptions tune a BusinessHours.
type BusinessHoursOptions struct {
	// Closed shows on closed days; From and To name inputs.
	Closed, From, To string
}

// BusinessHours sets open and close times for each weekday.
func BusinessHours(label string, week *[7]Hours, o BusinessHoursOptions) ui.Element {
	c := ui.Current()
	if label == "" || week == nil {
		panic("datetime: BusinessHours needs a label and a week")
	}
	for d, h := range week {
		if h.From < 0 || h.From >= 24*time.Hour || h.To < 0 || h.To >= 24*time.Hour {
			panic(fmt.Sprintf("datetime: BusinessHours day %d needs times within a day", d))
		}
	}
	def(&o.Closed, "Closed")
	def(&o.From, "%s opens")
	def(&o.To, "%s closes")
	t := ui.Untrack(c.Theme)
	names := i18n.Weekdays(locale(), i18n.Wide, true)
	first := int(c.Region().Peek().FirstWeekday)
	base := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Label(label)
	edit := func(d int, field string) {
		root.SetChanged()
		kit.Log("BusinessHours", "edited", "day", d, "field", field)
	}
	// 每天的状态先备好：视图只装配一轮，开关和时间输入都读自己的信号，
	// 宿主数组由 hostState 双向镜像，编辑后的时长再写回 week。
	open := make([]*ui.Signal[bool], 7)
	from := make([]*ui.Signal[time.Time], 7)
	to := make([]*ui.Signal[time.Time], 7)
	for d := range week {
		open[d] = hostState(&week[d].Open, nil)
		from[d] = ui.NewSignal(base.Add(week[d].From))
		to[d] = ui.NewSignal(base.Add(week[d].To))
	}
	return root.Children(func() {
		for i := range 7 {
			d := (first + i) % 7
			h := &week[d]
			hOpen, hFrom, hTo := open[d], from[d], to[d]
			ui.Row().Key(d).Style(s.Width(s.Fill), s.MinHeight(t.Space(10)), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(t.Space(36)), s.NoShrink(true)).Children(func() {
					kit.Change(ui.Switch(hOpen, names[d]), sound.Toggle, func() {
						edit(d, "open")
					})
				})
				// 关门的日子只留一行字：分支由信号决定，视图不重跑。
				ui.Show(func() bool { return !hOpen.Get() }, func() {
					kit.Muted(o.Closed).Style(kit.Enter)
				}, func() {
					ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), kit.Enter).Children(func() {
						// 1.0.0-beta.19 起 ui.TimeInput 回 *TimeInputElement（#4878），而 ui.Element
						// 是结构体不是接口，所以递给 kit.Change 前要取回内嵌的那一份。
						kit.Change(ui.TimeInput(hFrom).Label(fmt.Sprintf(o.From, names[d])).Element, sound.Tick, func() {
							h.From = hFrom.Peek().Sub(base)
							edit(d, "from")
						})
						kit.Muted("–")
						kit.Change(ui.TimeInput(hTo).Label(fmt.Sprintf(o.To, names[d])).Element, sound.Tick, func() {
							h.To = hTo.Peek().Sub(base)
							edit(d, "to")
						})
					})
				})
			})
		}
	})
}
