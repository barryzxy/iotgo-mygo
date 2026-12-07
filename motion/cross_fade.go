package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// CrossFade shows a or b, fading one into the other.
func CrossFade(showB bool, a, b func()) ui.Element {
	if a == nil || b == nil {
		panic("motion: CrossFade needs two contents")
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return ui.Box().Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(func() {
		w := ui.Box().Transition(fade).Key(showB)
		if showB {
			w.Children(b)
		} else {
			w.Children(a)
		}
	})
}
