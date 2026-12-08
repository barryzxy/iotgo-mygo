package datetime

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeRangeSliderOptions tune a TimeRangeSlider.
type TimeRangeSliderOptions struct {
	// Step divides a day; 30 minutes when zero.
	Step time.Duration
}

// TimeRangeSlider is two thumbs over one day.
func TimeRangeSlider(label string, from, to *time.Duration, o TimeRangeSliderOptions) ui.Element {
	c := ui.Current()
	const day = 24 * time.Hour
	if o.Step == 0 {
		o.Step = 30 * time.Minute
	}
	if label == "" || from == nil || to == nil || o.Step < time.Minute || day%o.Step != 0 ||
		*from < 0 || *from > *to || *to > day || *from%o.Step != 0 || *to%o.Step != 0 {
		panic(fmt.Sprintf("datetime: TimeRangeSlider %q needs 0 <= from <= to <= 24h on a %v step", label, o.Step))
	}
	t := ui.Untrack(c.Theme)
	loc := locale()
	write := func(d time.Duration) string {
		return i18n.FormatDate(loc, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(d), i18n.DateOptions{Skeleton: "jm"})
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// 宿主两端的时长由 hostState 看着，滑条读的是它们折成的分钟：外面写了，滑条跟着走。
	heldFrom, heldTo := hostState(from, nil), hostState(to, nil)
	lo := ui.NewSignal(float64(heldFrom.Peek()) / float64(time.Minute))
	hi := ui.NewSignal(float64(heldTo.Peek()) / float64(time.Minute))
	ui.Watch(heldFrom.Get, func(d, _ time.Duration) { lo.Set(float64(d) / float64(time.Minute)) })
	ui.Watch(heldTo.Get, func(d, _ time.Duration) { hi.Set(float64(d) / float64(time.Minute)) })
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			kit.Numeric(func() string { return write(time.Duration(lo.Get() * float64(time.Minute))) }).Style(s.FontWeight(600))
			kit.Muted("–")
			kit.Numeric(func() string { return write(time.Duration(hi.Get() * float64(time.Minute))) }).Style(s.FontWeight(600))
		})
		kit.Change(ui.RangeSlider(lo, hi, 0, day.Minutes(), o.Step.Minutes()).Label(label).Style(s.Width(s.Fill)), sound.Tick, func() {
			heldFrom.Set(onStep(lo.Peek(), o.Step))
			heldTo.Set(onStep(hi.Peek(), o.Step))
			root.SetChanged()
			kit.Log("TimeRangeSlider", "changed")
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			for h := 0; h <= 24; h += 6 {
				kit.Muted(write(time.Duration(h) * time.Hour)).Style(s.FontSize(t.Rem(0.75)))
			}
		})
	})
}

// onStep turns slider minutes into the nearest step.
func onStep(minutes float64, step time.Duration) time.Duration {
	return time.Duration(math.Round(minutes*float64(time.Minute)/float64(step))) * step
}
