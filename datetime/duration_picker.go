package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DurationPickerOptions tune a DurationPicker.
type DurationPickerOptions struct {
	// MaxHours caps hours, 23 when zero; Step steps minutes, 5.
	MaxHours, Step int
	// Hours and Minutes name the steppers; the formats write them.
	Hours, Minutes, HourFormat, MinuteFormat string
}

// DurationPicker sets hours and minutes with two steppers.
func DurationPicker(label string, d *time.Duration, o DurationPickerOptions) ui.Element {
	c := ui.Current()
	if o.MaxHours == 0 {
		o.MaxHours = 23
	}
	if o.Step == 0 {
		o.Step = 5
	}
	def(&o.Hours, "Hours")
	def(&o.Minutes, "Minutes")
	def(&o.HourFormat, "%.0f h")
	def(&o.MinuteFormat, "%.0f min")
	step := time.Duration(o.Step) * time.Minute
	if label == "" || d == nil || o.MaxHours < 0 || o.Step < 1 || 60%o.Step != 0 || *d < 0 ||
		*d > time.Duration(o.MaxHours)*time.Hour+time.Hour-step || *d%step != 0 {
		panic(fmt.Sprintf("datetime: DurationPicker %q needs a duration on a %v step", label, step))
	}
	t := ui.Untrack(c.Theme)
	held := hostState(d, nil)
	h, m := float64(*d/time.Hour), float64(*d%time.Hour/time.Minute)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3))).Label(label)
	// 两个步进器各写一个小数，合起来再落回宿主时长。通报来的时候步进器刚写完
	// 自己的信号，h 与 m 还是镜像过来的上一档，所以合时长的活推到下一拍，
	// 和 data/density_switch 同一口径。
	apply := func() {
		c := ui.Current()
		c.After(0, func() {
			held.Set(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
			root.SetChanged()
			kit.Log("DurationPicker", "changed", "minutes", int(held.Peek().Minutes()))
		})
	}
	return root.Children(func() {
		choice.Stepper(o.Hours, &h, 0, float64(o.MaxHours), 1, choice.StepperOptions{Format: o.HourFormat}).Key("hours").OnChange(apply)
		choice.Stepper(o.Minutes, &m, 0, float64(60-o.Step), float64(o.Step),
			choice.StepperOptions{Format: o.MinuteFormat}).Key("minutes").OnChange(apply)
	})
}
