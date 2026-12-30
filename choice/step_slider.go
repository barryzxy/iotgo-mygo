package choice

import (
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepSliderOptions tune a StepSlider.
type StepSliderOptions struct {
	// Labels name each tick; the values when empty.
	Labels []string
}

// StepSlider is a stepped slider with tick marks and labels.
func StepSlider(label string, value *float64, lo, hi, step float64, o StepSliderOptions) ui.Element {
	c := ui.Current()
	sliderArgs("StepSlider", label, value, lo, hi, step)
	steps := (hi - lo) / step
	n := int(math.Round(steps)) + 1
	if !(step > 0) || math.IsInf(step, 0) || math.Abs(steps-math.Round(steps)) > 1e-9 || n < 2 || n > 21 {
		panic("choice: " + who("StepSlider", label) + " needs a step dividing the range into at most 20")
	}
	if len(o.Labels) == 0 {
		for i := range n {
			o.Labels = append(o.Labels, strconv.FormatFloat(lo+step*float64(i), 'f', -1, 64))
		}
	}
	if len(o.Labels) != n {
		panic("choice: " + who("StepSlider", label) + " needs one label per tick")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		state := ptrFloat64(value)
		s := ui.SliderBase(state, lo, reach(lo, hi, step), ui.SliderOptions{Step: step}).Label(label).Style(style.Width(style.Fill))
		rail(s, func() float32 { return fraction(state.Get(), lo, hi) }, false, nil)
		kit.Change(s, sound.Tick, func() {
			root.SetChanged()
			kit.Log("StepSlider", "changed", "value", *value)
		})
		at := func(i int) bool { return i == int(math.Round((state.Get()-lo)/step)) }
		ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(7)), style.Padding(0, t.Space(2.5), 0, t.Space(2.5))).Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				for i, name := range o.Labels {
					spot := ui.Box().Style(style.Position(style.Absolute), style.InsetStart(style.Percent(float32(i)*100/float32(n-1))), style.Top(0)).Style(style.Width(0), style.Height(0)).Key(i)
					spot.Children(func() {
						ui.Box().Style(style.Attach(style.AnchorTop, style.AnchorTop), style.Background(style.Palette.TextMuted.Alpha(0.6))).Style(style.Width(1), style.Height(t.Space(1.5)))
						// 刻度得按内容算宽度：spot 是 Width(0) 的一个锚点，文字跟着它收缩
						// 就挤成零宽，五格只剩五道短线——与 ValueSlider 的气泡同一个坑。
						// Attach 的两个 AnchorTop 本身就把字面居中到刻度上，宽出来不偏。
						text := ui.Text(name).Style(style.SingleLine(true), style.Width(style.MaxContent), style.FontSize(t.Rem(0.8)), style.Attach(style.AnchorTop, style.AnchorTop), style.Top(t.Space(2)))
						text.Style(style.TextColor(ui.AnimateColorTo(func() style.Color {
							if at(i) {
								return style.Palette.Accent
							}
							return style.Palette.TextMuted
						}, quick).Get), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
					})
				}
			})
		})
	})
}
