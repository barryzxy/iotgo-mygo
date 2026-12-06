package feedback

import (
	"math"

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
func Meter(c *ui.Context, label string, value, lo, hi float64, o MeterOptions) ui.Element {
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
	tint := t.Success
	switch {
	case o.Critical > 0 && value >= o.Critical:
		tint = t.Danger
	case o.Warning > 0 && value >= o.Warning:
		tint = t.Warning
	}
	rad := t.Space(0.75)
	root := ui.Box(c).FillWidth().Height(t.Space(1.5)).Radius(rad).Background(t.Border).Clip().
		Role(ui.RoleMeter).Label(label).Range(lo, hi, value)
	return root.Children(func() {
		fill := ui.Box(c).Absolute().Start(0).Top(0).Bottom(0).Radius(rad).Background(tint)
		fill.WidthPercent(fill.AnimateTo("w", float32(v)*100, ui.Smooth))
	})
}
