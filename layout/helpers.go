package layout

import (
	"math"
	"time"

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

// grow eases 0 to 1 after first build.
func grow(e ui.Element) float32 {
	return e.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
}

var collapseSpring = ui.Snappy

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// collapseMotion springs a box's height in and out.
var collapseMotion = ui.ElementTransition{
	Animation: &collapseSpring,
	Enter:     &ui.Motion{Collapse: true, Opacity: 1},
	Exit:      &ui.Motion{Collapse: true, Opacity: 1},
}
