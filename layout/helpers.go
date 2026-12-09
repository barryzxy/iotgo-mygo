package layout

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// finite reports v is neither NaN nor infinite.
func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// unit is 1 for true, 0 for false.
func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

var collapseSpring = ui.Snappy

// collapseMotion springs a box's height in and out.
var collapseMotion = s.Of(
	s.Exit(s.Collapse(true)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}),
)
