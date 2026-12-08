package media

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
)

// SpeedMenuOptions tune a SpeedMenu.
type SpeedMenuOptions struct {
	// Format writes a speed; "%g×" when empty.
	Format string
}

// SpeedMenu picks a playback speed from a list.
func SpeedMenu(label string, speeds []float64, speed *float64, open *bool, o SpeedMenuOptions) ui.Element {
	if label == "" || len(speeds) == 0 || speed == nil || open == nil {
		panic(fmt.Sprintf("media: SpeedMenu %q needs a label, speeds and state", label))
	}
	def(&o.Format, "%g×")
	names := make([]string, len(speeds))
	for i, s := range speeds {
		if !(s > 0) || math.IsInf(s, 0) || slices.Index(speeds, s) != i {
			panic(fmt.Sprintf("media: SpeedMenu %q speeds must be distinct, finite and above 0", label))
		}
		names[i] = fmt.Sprintf(o.Format, s)
	}
	at := slices.Index(speeds, *speed)
	if at < 0 {
		panic(fmt.Sprintf("media: SpeedMenu %q speed must be one of its speeds", label))
	}
	// 打开的是速度的下标，宿主的 *speed 跟着它走：选完一项两处读的是同一个数。
	sp := host(speed)
	sel := ui.NewSignal(at)
	ui.Watch(sp.Get, func(v float64, _ float64) {
		if i := slices.Index(speeds, v); i >= 0 && i != sel.Peek() {
			sel.Set(i)
		}
	})
	shown := host(open)
	ui.Watch(sel.Get, func(i, _ int) { *speed = speeds[i] })
	b := opener(label, func() string { return names[sel.Get()] }, shown)
	menu(b, "SpeedMenu", label, names, sel, shown)
	return b
}
