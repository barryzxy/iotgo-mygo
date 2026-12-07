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
	t := c.Theme()
	loc := locale()
	write := func(d time.Duration) string {
		return i18n.FormatDate(loc, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(d), i18n.DateOptions{Skeleton: "jm"})
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			kit.Numeric(write(*from)).Style(s.FontWeight(600))
			kit.Muted("–")
			kit.Numeric(write(*to)).Style(s.FontWeight(600))
		})
		lo, hi := from.Minutes(), to.Minutes()
		// TODO(mygo 1.0): ui.RangeSlider takes a signal in 1.0, not a pointer: keep lo in a *ui.Signal and pass it
		// TODO(mygo 1.0): ui.RangeSlider takes a signal in 1.0, not a pointer: keep hi in a *ui.Signal and pass it
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		kit.Change(ui.RangeSlider(&lo, &hi, 0, day.Minutes(), o.Step.Minutes()).Label(label).Style(s.Width(s.Fill)), sound.Tick, func() {
			*from, *to = onStep(lo, o.Step), onStep(hi, o.Step)
			root.SetChanged()
			kit.Log("TimeRangeSlider", "changed")
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			for h := 0; h <= 24; h += 6 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(write(time.Duration(h) * time.Hour)).Style(s.FontSize(t.Rem(0.75)))
			}
		})
	})
}

// onStep turns slider minutes into the nearest step.
func onStep(minutes float64, step time.Duration) time.Duration {
	return time.Duration(math.Round(minutes*float64(time.Minute)/float64(step))) * step
}
