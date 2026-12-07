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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		s := ui.SliderBase(value, lo, reach(lo, hi, step), ui.SliderOptions{Step: step}).Label(label).Style(style.Width(style.Fill))
		rail(s, fraction(*value, lo, hi), false, nil)
		if kit.Changed(s, sound.Tick) {
			root.SetChanged()
			kit.Log("StepSlider", "changed", "value", *value)
		}
		at := int(math.Round((*value - lo) / step))
		// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingX(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingX(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(7)), style.Padding(0, t.Space(2.5), 0, t.Space(2.5))).Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				for i, name := range o.Labels {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .StartPercent(float32(i) * 100 / float32(n-1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.StartPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					spot := ui.Box().Style(style.Position(style.Absolute), style.InsetStart(style.Percent(float32(i)*100/float32(n-1))), style.Top(0)).Size(0, 0)
					spot.Children(func() {
						// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(style.Attach(style.AnchorTop, style.AnchorTop), style.Background(style.Palette.TextMuted.Alpha(0.6))).Size(1, t.Space(1.5))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Top(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						text := ui.Text(name).Style(style.SingleLine(true), style.FontSize(t.Rem(0.8)), style.Attach(style.AnchorTop, style.AnchorTop), style.Top(t.Space(2)))
						fg := style.Palette.TextMuted
						if i == at {
							fg = style.Palette.Accent
						}
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						text.TextColor(text.AnimateColor("fg", fg, quick))
					})
				}
			})
		})
	})
}
