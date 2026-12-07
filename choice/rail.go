package choice

import (
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rail draws slider track, fill and knob at frac.
func rail(s ui.Element, frac float32, vertical bool, extra func(knob ui.Element)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	kw, kh, h, side := t.Space(5), t.Space(4), t.Space(1.5), t.Space(5)
	if vertical {
		kw, kh = kh, kw
		s.Width(side).Style(style.PaddingY(kh / 2))
	} else {
		s.Height(side).Style(style.MinWidth(t.Space(20))).Style(style.PaddingX(kw / 2))
	}
	_, _, held := s.Dragged()
	rtl := c.Direction() == ui.RightToLeft
	return s.Children(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tr := ui.Box().Style(style.Position(style.Absolute), style.Radius(h/2), style.Background(style.Palette.Border))
			// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			fill := ui.Box().Style(style.Position(style.Absolute), style.Radius(h/2), style.Background(style.Palette.Accent))
			// TODO(mygo 1.0): .Radius(min(kw, kh) / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			knob := ui.Box().Style(style.Position(style.Absolute), style.Radius(min(kw, kh)/2), style.Background(style.Palette.AccentText), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 1.5, Blur: 7, Spread: 0, Color: kit.Shade(0.1)})).Style(style.Width(kw), style.Height(kh))

			if vertical {
				x := (side - h) / 2
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				tr.Style(style.Top(0)).Style(style.Bottom(0)).Style(style.Left(x)).Style(style.Width(h))
				// TODO(mygo 1.0): .HeightPercent is an attribute now: put s.HeightPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
				fill.Style(style.Bottom(0)).Style(style.Left(x)).Style(style.Width(h)).Style(style.Height(style.Percent(frac * 100)))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BottomPercent is an attribute now: put s.BottomPercent(…) in the element's Style, given a signal or a function of the state
				knob.Style(style.Bottom(style.Percent(frac * 100))).Style(style.Left((side - kw) / 2)).Style(style.Translate(0, kh/2))
			} else {
				y := (side - h) / 2
				// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .End is an attribute now: put s.End(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Start is an attribute now: put s.Start(…) in the element's Style, given a signal or a function of the state
				tr.Style(style.InsetStart(0)).Style(style.InsetEnd(0)).Style(style.Top(y)).Style(style.Height(h))
				// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Start is an attribute now: put s.Start(…) in the element's Style, given a signal or a function of the state
				fill.Style(style.InsetStart(0)).Style(style.Top(y)).Style(style.Height(h)).Style(style.Width(style.Percent(frac * 100)))
				dx := -kw / 2
				if rtl {
					dx = kw / 2
				}
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .StartPercent is an attribute now: put s.StartPercent(…) in the element's Style, given a signal or a function of the state
				knob.Style(style.InsetStart(style.Percent(frac * 100))).Style(style.Top((side - kh) / 2)).Style(style.Translate(dx, 0))
			}
			pose := style.Transform{}
			if held {
				pose.Scale = 1.2
			}
			knob.AnimatePose(pose, ui.Snappy)
			if extra != nil {
				knob.Children(func() { extra(knob) })
			}
		})
	})
}

// reach is hi as MyGo's step grid reaches it.
func reach(lo, hi, step float64) float64 {
	if step <= 0 {
		return hi
	}
	// MyGo drops a top above hi before rounding.
	if top := lo + math.Round((hi-lo)/step)*step; top > hi && snap(top, lo, step) == hi {
		return top
	}
	return hi
}

// fraction is where v sits from lo to hi.
func fraction(v, lo, hi float64) float32 {
	return float32(max(0, min(1, (v-lo)/(hi-lo))))
}

// released plays Tick after a drag or key move.
func released(s ui.Element, component string, value float64) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	moved := ui.Local(s, "moved", func() bool { return false })
	*moved = *moved || s.Changed()
	if _, _, held := s.Dragged(); *moved && !held {
		*moved = false
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", value)
	}
}

// sliderArgs panics on a bad slider range or step.
func sliderArgs(component, label string, value *float64, lo, hi, step float64) {
	if label == "" || value == nil || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) ||
		!(*value >= lo && *value <= hi) || !(step >= 0) || math.IsInf(step, 0) {
		panic("choice: " + who(component, label) + " needs a label, finite lo < hi, a value within and a finite step")
	}
}

// onStep reports whether MyGo's slider snap keeps v.
func onStep(v, lo, step float64) bool { return snap(v, lo, step) == v }

// snap rounds v to whole steps, as MyGo does.
func snap(v, lo, step float64) float64 {
	s := lo + math.Round((v-lo)/step)*step
	if d := max(decimals(step), decimals(lo)); d < 15 {
		r, err := strconv.ParseFloat(strconv.FormatFloat(s, 'f', d, 64), 64)
		if err != nil {
			panic(err)
		}
		s = r
	}
	return s
}

// decimals counts the digits after the point, as MyGo does.
func decimals(v float64) int {
	mant, exp, _ := strings.Cut(strconv.FormatFloat(math.Abs(v), 'e', -1, 64), "e")
	e, err := strconv.Atoi(exp)
	if err != nil {
		panic(err)
	}
	digits := 0
	if _, frac, ok := strings.Cut(mant, "."); ok {
		digits = len(frac)
	}
	return max(digits-e, 0)
}
