package feedback

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MeterOptions set where a Meter changes colour, on the same scale as lo..hi.
type MeterOptions struct {
	// Warning is the value from which the bar reads caution; zero leaves it unused.
	Warning float64
	// Critical is the value from which the bar reads danger; zero leaves it unused.
	Critical float64
}

// Meter is a level bar for a reading within lo..hi, coloured by thresholds: it is
// the styled sibling of ui.Meter. Progress fills 0..1 in one colour and
// LevelMeter is an audio VU with a falling peak; a Meter instead shows
// how far a value has climbed toward a limit, turning warning then danger
// as it passes the thresholds. The fill eases; assistive tech reads it.
func Meter(label string, value, lo, hi float64, o MeterOptions) ui.Element {
	c := ui.Current()
	if label == "" || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		panic("feedback: Meter needs a label and finite lo < hi")
	}
	v := (value - lo) / (hi - lo)
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	t := c.Theme()
	// Thresholds are compared against the reading itself, so a caller can place
	// them anywhere in lo..hi; the highest state crossed wins.
	tint := s.Palette.Success
	switch {
	case o.Critical > 0 && value >= o.Critical:
		tint = s.Palette.Danger
	case o.Warning > 0 && value >= o.Warning:
		tint = s.Palette.Warning
	}
	rad := t.Space(0.75)
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
		Role(ui.RoleMeter).Label(label).Range(lo, hi, value)
	return root.Children(func() {
		// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(rad), s.Background(tint))
		// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		w := ui.AnimateTo(func() float32 { return float32(v) }, ui.Smooth)
		fill.Style(s.Width(func() s.Length { return s.Percent(w.Get() * 100) }))
	})
}
