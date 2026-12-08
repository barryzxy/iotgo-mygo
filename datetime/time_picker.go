package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimePickerOptions tune a TimePicker.
type TimePickerOptions struct {
	// Step is minutes between choices, dividing 60; 5 when zero.
	Step int
	// Hours, Minutes and Period name the wheels.
	Hours, Minutes, Period string
}

// TimePicker turns hour and minute wheels in the region's cycle.
func TimePicker(label string, at *time.Time, o TimePickerOptions) ui.Element {
	c := ui.Current()
	if o.Step == 0 {
		o.Step = 5
	}
	if label == "" || at == nil || o.Step < 1 || 60%o.Step != 0 {
		panic(fmt.Sprintf("datetime: TimePicker needs a label, a time and a step dividing 60, not %d", o.Step))
	}
	def(&o.Hours, "Hours")
	def(&o.Minutes, "Minutes")
	def(&o.Period, "AM or PM")
	t := ui.Untrack(c.Theme)
	h12 := twelve()
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)))
	held := dateState(at)
	var hours []string
	if h12 {
		for h := range 12 {
			hours = append(hours, fmt.Sprint((h+11)%12+1))
		}
	} else {
		for h := range 24 {
			hours = append(hours, fmt.Sprintf("%02d", h))
		}
	}
	var mins []string
	for m := 0; m < 60; m += o.Step {
		mins = append(mins, fmt.Sprintf("%02d", m))
	}
	periods := []string{}
	if h12 {
		am, pm := i18n.DayPeriods(locale(), i18n.Abbreviated)
		periods = []string{am, pm}
	}
	// 轮子只在宿主被外面改动时重排：用户自己转轮子走 apply，整行不重造，
	// 焦点和轮子正跟着的那段缓动都留得住。
	ours, gen := held.Peek(), ui.NewSignal(0)
	ui.Watch(held.Get, func(v, _ time.Time) {
		if !v.Equal(ours) {
			ours = v
			gen.Set(gen.Peek() + 1)
		}
	})
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.DynamicOn(gen.Get, func(int) {
			now := held.Peek()
			hour, minute, period := now.Hour(), now.Minute()/o.Step, now.Hour()/12
			if h12 {
				hour %= 12
			}
			// 轮子直接写自己那份指针，通报来时已是新值，不用再延后一拍。
			apply := func() {
				h := hour
				if h12 {
					h += 12 * period
				}
				// 日期现读宿主：连着转两只轮子时，上一只写下的时刻不能被装配
				// 时抄下的 now 盖回去。
				at := held.Peek()
				next := time.Date(at.Year(), at.Month(), at.Day(), h, minute*o.Step, 0, 0, at.Location())
				ours = next
				held.Set(next)
				root.SetChanged()
				kit.Log("TimePicker", "changed")
			}
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				choice.Wheel(o.Hours, hours, &hour).Key("hours").OnChange(apply)
				ui.Text(":").Style(s.FontWeight(s.Bold))
				choice.Wheel(o.Minutes, mins, &minute).Key("minutes").OnChange(apply)
				if h12 {
					choice.Wheel(o.Period, periods, &period).Key("period").OnChange(apply)
				}
			})
		})
	})
}
